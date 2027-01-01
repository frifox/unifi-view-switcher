# UniFi API notes

Collected 2026-12-31 from the home console (10.0.0.1): **Protect 7.4.119**, **Network 11.1.69**.
The church console was not checked and may run other versions.

| File | Contents |
|---|---|
| [protect-api.md](protect-api.md) | Protect integration API: every documented endpoint and type |
| [network-api.md](network-api.md) | Network integration API: same |
| [spec/](spec/) | OpenAPI 3.1 JSON with descriptions and examples removed, usable for code generation |

Sections below are marked **Tested** (seen on the home console, read-only requests) or **Untested**.

## Important: which live views can be modified

**A view that this app modifies MUST be created by, and belong to, the same API key.**

The app can read other views, but not change them. Tested on 7.4.119: `PATCH /proxy/protect/integration/v1/liveviews/{id}` on a shared (`isGlobal: true`) view owned by another user, with the body unchanged, returned:

```
403 {"error":"Unauthorized request","name":"UNAUTHORIZED","requiredAccess":"write","modelKey":"liveview"}
```

So let the app create its own views (`view_name` in the config), and do not point it at a view made by hand in Protect under another account. Protect's code shows why: each API key acts as its own user, so even a second key created by the same account is a different owner. See [Live view management](protect-api.md#live-view-management).

**To see the views the app created in the console UI, you must tick the "Show Shared Multi-Views" checkbox.**

`GET /proxy/users/api/v2/user/self` (private) answers an API key with the account that created it, but views created with the key were owned by a different user, and that account's own views could not be changed. To learn which user the key writes as, look at the `owner` of a view it created.

## Request format

```bash
curl -k -X GET 'https://10.0.0.1/proxy/protect/integration/v1/meta/info' -H 'X-API-KEY: YOUR_API_KEY' -H 'Accept: application/json'
```

| App | Base path |
|---|---|
| Protect | `https://{console}/proxy/protect/integration` |
| Network | `https://{console}/proxy/network/integration` |

- API keys are created in the application's Integrations section.
- `-k` skips certificate verification (self-signed certificate). The rewrite should pin the certificate or make skipping it a setting.
- Send `Content-Type: application/json` with request bodies.

## Protect URIs (Tested)

The UniFi docs and OpenAPI spec list paths as `/v1/...`. The real URI is `/proxy/protect/integration/v1/...`.

The legacy code already uses that form, and all its URIs match the spec:

| Legacy file | Request | Tested |
|---|---|---|
| `client.AppVersion.go` | `GET /proxy/protect/integration/v1/meta/info` | 200 |
| `client.Nvr.go` | `GET /proxy/protect/integration/v1/nvrs` | 200 |
| `client.Cameras.go` | `GET /proxy/protect/integration/v1/cameras` | 200 |
| `client.LiveViews.go` | `GET /proxy/protect/integration/v1/liveviews` | 200 |
| `client.LiveViews.Create.go` | `POST /proxy/protect/integration/v1/liveviews` | write, not sent |
| `client.SwitchViewToCamera.go` | `PATCH /proxy/protect/integration/v1/liveviews/{id}` | write, not sent (`GET` on this URI: 200) |

Other forms, tried with `GET` and the API key:

| URI form | Result |
|---|---|
| `/proxy/protect/integration/liveviews` (no `/v1`) | 404 JSON |
| `/proxy/protect/integrations/v1/...` (plural) | 401 |
| `/proxy/protect/api/v1/...`, `/proxy/protect/api/integration/v1/...` | 401 |
| `/proxy/protect/v1/...`, `/integration/v1/...`, `/v1/...` | **200 with an HTML page** |

The last row is a trap: a wrong path can return 200. Require `Content-Type: application/json` as well as a 2xx status.

## Rate limit (Tested)

Protect responses carry `RateLimit-Policy: "10-in-1sec"; q=10; w=1` and a `RateLimit` header with the remaining count (`r=`). The pages and specs we read did not lead to this finding; it comes from the response headers.
Over the limit the reply is 429 with `{"error":"Too many requests","name":"TOO_MANY_REQUESTS_ERROR","windowMs":1000,"limit":10}` (seen once, just after a service restart that followed a config check). No such header was seen on the Network `/v1/info` response.

Budget for it: one shared client with a limiter, and back off on 429.

## Errors (Tested)

There are three shapes, so check the HTTP status first and treat the body as optional detail.

| Source | Status | Body |
|---|---|---|
| Missing or wrong key (Protect path) | 401 | `{"error":{"code":401,"message":"Unauthorized"}}` |
| Protect app | 400, 404 | `{"error":"...","name":"NOT_FOUND","entity":"liveview","id":"..."}` (extra fields vary) |
| Network app | 400, 404 | `{"statusCode","statusName","code","message","timestamp","requestPath","requestId"}` |

## Pagination and filtering (Network)

List endpoints return `{offset, limit, count, totalCount, data[]}`. Documented: `offset` default 0, `limit` default 25, maximum 200. Protect lists are plain arrays with no paging.

`filter=` syntax (documented; only a malformed filter was tried, which returns 400):

- `property.function(args)`, for example `name.like('guest*')`
- Combine with `and(...)`, `or(...)`, `not(...)`
- Strings in single quotes (double a quote to escape it); timestamps ISO 8601
- Functions: `isNull isNotNull eq ne gt ge lt le like in notIn`; sets: `isEmpty contains containsAny containsAll containsExactly`
- In `like`, `.` matches one character, `*` any number, `\` escapes

Filterable properties are listed per endpoint in [network-api.md](network-api.md).

## Where the docs and reality differ

### Tested

- `GET /v1/nvrs` returns a **single object**. `armMode.armProfileId` is marked required but was absent.
- Cameras: `lcdMessage` is marked required but was absent.
- `GET /v1/arm-profiles` returns 400 when the global alarm manager is enabled. `GET /v1/external/arm-profiles` returned 200.
- Live view, viewer, chime and user responses matched their schemas.

Do not fail parsing on a missing "required" field or an unknown one.

### Proven by the legacy code (it worked in use; not re-sent on 7.4.119)

**`PATCH /proxy/protect/integration/v1/liveviews/{id}`** accepts a body without four "required" fields.

| Field | Spec | Legacy sends |
|---|---|---|
| `id` | required | omitted (URI only) |
| `modelKey` | required | omitted |
| `isDefault` | required | omitted |
| `owner` | required | omitted |
| `name` | required | from the existing view |
| `isGlobal` | required | from the existing view |
| `layout` | required | from the existing view |
| `slots` | required | one slot: `cameras: [id]`, `cycleMode: "motion"`, `cycleInterval: 0` |

**`POST /proxy/protect/integration/v1/liveviews`** takes the same four fields: `name: "Switched"`, `isGlobal: true`, `layout: 1`, one slot with `cycleInterval: 1`. It only runs when no `Switched` view exists, so normal use exercises it far less than `PATCH`.

Both require status 200, which matches the spec.

**Confirmed on 7.4.119 by the rewrite:** the four-field `PATCH` works, including `layout: 2` with two one-camera slots. The four-field `POST` also works (three views created), as does `PATCH /v1/viewers/{id}` with only `{"liveview": "<id>"}`.

### Response fields the legacy code reads

All exist in the spec and in live responses.

| Endpoint | Fields used | Fields decoded but unused |
|---|---|---|
| `GET .../v1/meta/info` | `applicationVersion` | |
| `GET .../v1/nvrs` (single object) | `name` | `id` |
| `GET .../v1/cameras` | `id`, `name` | |
| `GET .../v1/liveviews` | `id`, `name`, `isGlobal`, `layout` | `modelKey`, `isDefault`, `owner`, `slots` |

### Documented but unused by the legacy code

`GET`/`PATCH .../v1/viewers`, `GET .../v1/liveviews/{id}`, the WebSocket subscriptions and camera snapshots.

## WebSockets (Tested)

`wss://{console}/proxy/protect/integration/v1/subscribe/{devices|events}` accepts the `X-API-KEY` header on the upgrade request (101).
`devices` delivered a JSON text message (`{"type":..., "item":{...}}`) within 20 s. `events` was silent during one 20 s wait, so its delivery is unconfirmed.
`/v1/subscribe/updates` was not tried.

Use these to notice camera, viewer and live view changes without restarting. Reconnect automatically and re-read full state after each reconnect.

## Undocumented (private) endpoints (Tested, GET only)

These belong to the UniFi web apps, can change in any update, and should be a last resort.

| Path | With API key |
|---|---|
| `/proxy/network/api/s/default/stat/device-basic` | 200 |
| `/proxy/network/v2/api/site/default/clients/active` | 200 |
| `/api/system` | 200 (not tried without the key) |
| `/proxy/protect/api/bootstrap`, `/cameras`, `/liveviews`, `/viewers` | 401 |

The private Protect API did not accept the key. It is generally used with a username/password session, which was not tried here.

## Deleting live views

The integration API has no delete: `DELETE /proxy/protect/integration/v1/liveviews/{id}` returns 404 `endpoint not found`.

The Protect web app deletes with `DELETE /proxy/protect/api/liveviews/{id}` (read from its JavaScript; **not executed**). That is the private API: it returns 401 to an API key, so it needs a signed-in user session. Delete views in the Protect UI.

## Public developer site

Ubiquiti publishes this API at `https://developer.ui.com/protect/v7.4.120/llms.txt`, with an [OpenAPI spec](https://developer.ui.com/protect/v7.4.120/openapi.json) and a Postman collection. Its 7.4.120 spec has the same operations and types as our 7.4.119 copy (compared without descriptions and examples).

- **Creating a live view needs four fields.** Ubiquiti's [Ansible example](https://developer.ui.com/protect/v7.4.120/quick_start.ansible) posts only `name`, `layout`, `isGlobal` and `slots`, as this app does, although the spec marks eight as required. Protect's code confirms it: those four, all required. Other spec errors are listed in [protect-api.md](protect-api.md#checked-against-the-server-code).
- **Cloud Connector (Untested).** The spec also lists `https://api.ui.com/v1/connector/consoles/{consoleId}/proxy/protect/integration` for reaching a console through Ubiquiti's cloud. It may need a different kind of API key. This app talks to the console directly, which needs no internet.

## Relevant to the viewport rewrite

- **Two ways to change what a screen shows:**
  1. Rewrite the slots of one live view (legacy): `PATCH /v1/liveviews/{id}`.
  2. Keep prepared live views and repoint the screen: `PATCH /v1/viewers/{id}` with `{"liveview": "<id>"}` (**Tested** by the rewrite).
  Option 2 handles several screens and multi-camera layouts without editing view contents.
- `layout` ranges from 1 to 26. Each slot needs `cameras`, `cycleMode` (`motion` or `time`) and `cycleInterval` (seconds). The two views on the home console had as many slots as their `layout` value (1 and 8).
- `GET /v1/cameras/{id}/snapshot` returns a JPEG (**Tested**), useful for camera pickers in the UI.
- `POST /v1/alarm-manager/webhook/{id}` goes the **other way**: it triggers Protect alarms configured with that ID. It is not how Protect calls this service.

## Refreshing these docs

- Browser: `https://unifi.ui.com/consoles/{consoleId}/unifi-api/protect` (or `/network`).
- Network spec: `GET https://{console}/proxy/network/api-docs/integration.json` works with the API key.
- Protect spec: `GET https://{console}/proxy/protect/api-docs/integration.json` returns 401 with the key. It was read through the signed-in browser page. With SSH access it is also the file `/usr/share/unifi-protect/app/fixtures/integration/openapi.json`.
- Server behavior: Protect's server is minified JavaScript in `/usr/share/unifi-protect/app/service.js`, which can be searched as text. Do not copy Ubiquiti's code into this repo.
