deploy-home:
	GOOS=linux GOARCH=amd64 go build -o events.exe
	scp events.exe root@10.10.10.127:events.new
	ssh root@10.10.10.127 "mv events events.old && mv events.new events"
	ssh root@10.10.10.127 "systemctl restart events"

deploy-church:
	GOOS=linux GOARCH=arm64 go build -o viewport.exe
	scp viewport.exe root@10.0.0.198:/persistent/viewport/view.new
	ssh root@10.0.0.198 "cd /persistent/viewport; mv view view.old && mv view.new view"
	ssh root@10.0.0.198 "systemctl restart viewport"
	rm viewport.exe

# ---- rewrite (cmd/unifi-view-switcher) ----
# Put your own server in local.mk (not committed): SERVER = root@your-server
-include local.mk
SERVER ?= root@10.0.0.2

.PHONY: ui test deploy logs

# Node is needed to build the web UI, on the build machine only. Homebrew's
# node@24 is used when present.
NODE_BIN ?= $(wildcard /opt/homebrew/opt/node@24/bin)

# The UI is built into internal/app/web, which the Go binary embeds.
ui:
	cd ui && PATH="$(NODE_BIN):$$PATH" && export PATH && { [ -d node_modules ] || npm ci --no-audit --no-fund --ignore-scripts; } && npm run build

test: ui
	go test -race ./...

deploy: test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o build/unifi-view-switcher ./cmd/unifi-view-switcher
	ssh $(SERVER) "mkdir -p /root/unifi-view-switcher"
	scp build/unifi-view-switcher deploy/unifi-view-switcher.service deploy/install.sh deploy/config.example.toml deploy/journald.conf $(SERVER):/root/unifi-view-switcher/
	ssh $(SERVER) "sh /root/unifi-view-switcher/install.sh"

logs:
	ssh $(SERVER) "journalctl -u unifi-view-switcher -f -o cat"
