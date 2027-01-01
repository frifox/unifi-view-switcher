# Viewport switcher: rewrite plan

Drafted 2026-12-31. API details are in [README.md](README.md).

## Goal

Park a UniFi Viewport on one camera. When something specific happens, show the relevant camera for N seconds, then return. **Switch as fast as possible.** No video processing: the app only decides and switches.

A new trigger during the N seconds switches to its camera and restarts the timer.

## What was checked

| Finding | Consequence |
|---|---|
| The public API has an event WebSocket (`/v1/subscribe/events`) that accepts the API key | Camera detections may need **no automations or webhooks** |
| Its `smartDetectZone` event has camera and object types, **no zone** (from the spec) | Zone filtering needs another route if one camera has two zones with the same type |
| The private API does report the zone on each detection | A fallback, but it needs a local username and password |
| VM: Debian 13, x86_64, 4 CPUs, 2 GB RAM, 0.3 ms ping to the console, nothing listening but SSH, no Go or curl | Ample. Build on the Mac and copy one binary |

### Zones

At the time of writing, each watched camera had only one smart zone per object type, so **camera + object type already identifies the zone**.

## Measured: one walk-in at Entrance (2026-12-31)

| Camera | `add` received after detection `start` |
|---|---|
| Entrance | 2.30 s |
| Entrance (rear) | 2.37 s |

- Console and Mac clocks differed by under 0.15 s, so the delay is about 2.4 s. One walk, not a distribution.
- `start` is when Protect says the detection began, which may be later than when the person stepped into view.
- `add` arrives while the detection is still running (it ended about 10 s after `start`). The `end` value arrived in updates 17 s after `start`.
- The `add` message already had the object type `person`.
- **Both entrance cameras fired, 15 ms apart**, the rear one first.
- Not yet compared: an automation webhook or the private WebSocket for the same walk.

**Live switching (method B, `Dynamic` view):** the `PATCH` for two cameras took 66 ms from webhook to response, and the one back to one camera 38 ms. Time until the picture appears on the monitor is not yet measured.

**Method A (viewer) tried:** once the per-target views existed, switches took 26 to 59 ms (request to response), much the same as method B (26 to 66 ms). Which one puts the picture on the monitor sooner still has to be judged by eye.

## Event sources

**Both the WebSocket and the webhook are required**, and each rule chooses which it uses. All sources produce the same internal event: `{source, camera, type, time, id}`.

1. **Protect event WebSocket** (primary, no setup in Protect).
2. **`GET` or `POST /event`** with `Authorization: Bearer <token>`:
   - Shelly (gate open/close) calling the app directly. This is one hop shorter than going through Protect. Whether your Shelly can send a header is unchecked; the fallback is a token in the URL for that source only.
   - Protect automations, for anything the WebSocket cannot express, and to compare speed.
   - The caller names the trigger: `/event?trigger=gate-open`. Unknown requests are logged so they can be turned into a rule in the UI.
3. **Private WebSocket** (only if zones become necessary). Undocumented, can break on updates, and needs a local read-only user that you would create.

**Comparing the two later:** the event log records the arrival time of every message from both sources, matched by camera and time, including ones that did not switch anything. The same detection arriving twice only extends the timer.

## Behaviour

- One goroutine owns the state (`parked` or `showing camera X until T`).
- A matching event shows its camera and sets `T = now + N`. The latest event wins.
- Rules need a **priority** for near-simultaneous events: one walk fires both entrance cameras, and "latest wins" would make the choice random. A lower-priority event is ignored only within a short window (default 2 s) after a switch; after that the latest event wins again. A higher-priority one takes over at once.
- Same camera already showing: only extend the timer, no API call.
- One Protect event fires a rule once, even though it sends `add` and later updates. An update that adds a new object type can fire its rule.
- Timer expires: return to the parked camera.
- Startup and reconnect: put the parked camera back.
- Events missed while disconnected are not replayed.
- Failed switches retry with a short backoff; a newer event replaces the pending one.

## Switching method (decide by measurement)

| Method | How | Notes |
|---|---|---|
| A. Repoint the viewer | One prepared live view per camera; `PATCH /v1/viewers/{id}` | Clean, supports several screens and layouts. Never tried |
| B. Rewrite one view | `PATCH /v1/liveviews/{id}` slots (legacy) | Proven in use |

Use whichever puts the picture on the monitor sooner.

## Latency

The app can only shorten its own part. Log a timestamp at each stage:

1. Detection start (event `start`) to message received: Protect's delay
2. Received to request sent: ours, target under 5 ms
3. Request to response: console
4. Response to picture on the monitor: Viewport, measured by filming it

Keep one warm HTTPS connection, react to the first `add` message, and never wait for a thumbnail or the event end. The client stays within 10 requests per second.

## The entrance pair

Entrance (front-facing) and Entrance (rear-facing) cover the same location, so one walk fires both. A target can therefore be:

- **One camera**, with rule priority deciding which wins, or
- **A view with both cameras side by side**, with both rules pointing to it. No priority to tune and no video processing.

Targets support one or more cameras, so either is a configuration choice.

## Configuration and UI

```
park:     camera
hold:     default N seconds
targets:  name, one or more cameras (+ its live view), optional N override
rules:    name, source, camera or trigger name, object types, schedule?, -> target (list order = priority)
```

Many rules may point to one target.

UI pages:

- **Status:** what is on screen, countdown, connection health
- **Cameras:** snapshots to identify them; pick the parked camera
- **Rules:** create, edit, enable, test
- **Events:** live log including ignored events, with "create rule from this"
- **Settings:** console address, API key (write-only), viewer, tokens

## Deployment

- Go, one binary with the UI embedded, no database.
- `/etc/unifi-view-switcher/config.toml`, written atomically by the app; secrets in a separate root-readable file.
- systemd service as its own user, allowed to bind port 80, restarts on failure.
- `make deploy` copies to `root@10.0.0.2`, keeps the previous binary for rollback.
- UI login with a password, which returns a 30-day JWT sent as a bearer header (no session list, no revocation); `/event` uses its own bearer token.
- Port 80 is unencrypted, so tokens are readable on the LAN. HTTPS can be added later.

## Phases

| # | Work | Done when |
|---|---|---|
| 0 | Measure: event delay (first sample done), then methods A and B on the monitor | Numbers recorded, method chosen |
| 1 | Engine, Protect WebSocket and `/event` webhook, config file, deploy | Car or person on Driveway switches the monitor and returns |
| 2 | UI | Rules managed without editing files |
| 3 | Hardening: reconnects, health, logs, backups | Survives console and VM restarts unattended |
| Later | Private WebSocket for zones; video overlay on bigger hardware | As needed |

## Open points

- Is the 2.4 s delay Protect's own, or specific to the public WebSocket? To be compared with an automation webhook later.
- Entrance pair (decided): only `Entrance` triggers, and only it is shown. The rear camera has no rule.
- Default N (decided): 7 s. The legacy code used 10 s.
- Should a detection that is still in progress keep the camera up past N? The plan says no.
- Is the church site to move to the new app too?
