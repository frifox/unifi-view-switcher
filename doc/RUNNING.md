# Running UniFi View Switcher

Code: `cmd/unifi-view-switcher` and `internal/`. The legacy code in the repository root is unchanged.

`10.0.0.2` in these notes is an example address. Put your server in an uncommitted `local.mk` as `SERVER = root@your-server`.

## Web UI source

React, built with Vite, in `ui/`. The build goes to `internal/app/web/` (generated: do not edit) and is embedded in the Go binary, so the server still gets a single file and needs no Node.

`make ui` builds it; `make test` and `make deploy` do so first. For live editing against the running server:

```bash
cd ui && PATH="/opt/homebrew/opt/node@24/bin:$PATH" npm run dev
```

## Files on the server

| Path | Contents |
|---|---|
| `/etc/unifi-view-switcher/config.toml` | Targets and rules; start from `deploy/config.example.toml` |
| `/etc/unifi-view-switcher/secrets.toml` | `api_key`, `webhook_token`, optional `url_token` |
| `/usr/local/bin/unifi-view-switcher` | Program; the previous one is kept as `.old` |

Change settings in the web UI: they apply at once. A file edited by hand needs `systemctl restart unifi-view-switcher`. Each save keeps the previous version as `.bak`.

## Web UI

`http://10.0.0.2/`. Set its password first (run from the Mac; also how to reset a forgotten one):

```bash
ssh -t root@10.0.0.2 'unifi-view-switcher -set-password && systemctl restart unifi-view-switcher'
```

## Commands

```bash
make deploy
```

```bash
make logs
```

Check the config against the console without changing anything (run on the server):

```bash
/usr/local/bin/unifi-view-switcher -check
```

## Logs

The installer limits the system journal to 30 days or 1 GB (`/etc/systemd/journald.conf.d/50-size-limit.conf`).

## Endpoints

| Request | Auth |
|---|---|
| `GET` or `POST /event?trigger=<name>` | `Authorization: Bearer <webhook_token>` |
| `GET /status` | same |
| `GET /healthz` | none; 503 while the Protect event stream is down |

## Going live

`dry_run = true` logs what would be shown and changes nothing. To switch the real screen, set `switch.viewer`, choose `switch.method`, then set `dry_run = false`.
The viewer is pointed at a live view owned by the app (`view_name`), so existing views are not edited.
To see the views the app created in the Protect console UI, tick the **"Show Shared Multi-Views"** checkbox.
