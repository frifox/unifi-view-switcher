# UniFi View Switcher

Keeps a UniFi Viewport parked on one view and switches it to another camera for a few seconds when something happens: a UniFi Protect detection, or a webhook.

- One Go binary with a React web UI embedded
- Camera and object-type rules, ordered by priority
- `GET`/`POST /event` webhook with a bearer token
- Runs as a systemd service

## Build and deploy

Needs Go 1.25+ and Node 24+ on the build machine. The server needs neither.

```bash
make test
```

```bash
make deploy SERVER=root@your-server
```

See [doc/RUNNING.md](doc/RUNNING.md) to set it up, [doc/PLAN.md](doc/PLAN.md) for the design, and [doc/README.md](doc/README.md) for notes on the UniFi API.

The Go files in the repository root are the earlier, minimal version, kept for reference.
