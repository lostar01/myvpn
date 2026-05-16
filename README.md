# myvpn (Go backend + Xray VLESS/TLS/gRPC frontend)

This repository provides a production-oriented starter for a compliant secure-access stack:

- `Xray` as Internet-facing entrypoint (`VLESS + TLS + gRPC`)
- `myvpn-server` as trusted-proxy-only encrypted tunnel ingress
- `myvpn-client` as Linux TUN tunnel client
- Web admin console for monitoring and basic server config management

## Security boundaries

- This project is intended for legal, authorized network security use.
- It does not implement anti-detection or traffic disguise behaviors.

## Project layout

- `cmd/server`: server entrypoint
- `cmd/client`: client entrypoint
- `internal/admin`: web admin UI + auth + config apply
- `internal/config`: YAML config loading/validation
- `internal/proxy`: server trusted proxy checks + stream/TUN bridge
- `internal/dataplane`: encrypted frame codec + replay window
- `internal/tunnel`: Linux TUN implementation + client runtime
- `internal/session`: server-side session accounting
- `internal/httpapi`: server `/healthz`, `/sessions`, `/metrics`
- `scripts/*.sh`: Linux route/NAT helper scripts
- `deployments/systemd/*.service`: service units for auto-start

## Runtime prerequisites

- Go 1.22+
- Linux host for TUN runtime (`/dev/net/tun`)
- `CAP_NET_ADMIN` capability (or root)

## Config files

- Server: `config.yaml` (from `config.example.yaml`)
- Client: `config.client.yaml` (from `config.client.example.yaml`)

Both sides must share the same `security.psk_hex`.

## Build

```bash
make build
```

## Run server/client

Server:

```bash
sudo MYVPN_CONFIG=./config.yaml ./bin/myvpn-server
```

Client:

```bash
sudo MYVPN_CONFIG=./config.client.yaml ./bin/myvpn-client
```

## Web admin

Enable via server config `admin.enabled: true`.

Open:

- `http://<server-ip>:9091/admin/login`

Demo credentials in sample config:

- username: `admin`
- password: `admin123`

Generate a new password hash:

```bash
printf 'your-password' | sha256sum
```

Admin APIs:

- `GET /admin/api/overview`
- `GET /admin/api/sessions`
- `GET /admin/api/config`
- `PUT /admin/api/config`
- `POST /admin/api/config/apply` (calls `systemctl restart myvpn-server`)

## Bring up Linux networking

Start the binaries first so TUN devices exist, then run scripts.

Server side:

```bash
sudo TUN_DEV=tun0 TUN_CIDR=10.66.0.1/24 WAN_IF=eth0 ./scripts/server-up.sh
```

Client side:

```bash
sudo TUN_DEV=tun1 TUN_CIDR=10.66.0.2/24 VPN_SUBNET=10.66.0.0/24 ./scripts/client-up.sh
```

Tear down:

```bash
sudo TUN_DEV=tun1 VPN_SUBNET=10.66.0.0/24 ./scripts/client-down.sh
sudo TUN_DEV=tun0 WAN_IF=eth0 ./scripts/server-down.sh
```

## systemd deployment

Use provided unit files:

- [`deployments/systemd/myvpn-server.service`](/Users/lostar01/code/myvpn/deployments/systemd/myvpn-server.service)
- [`deployments/systemd/myvpn-client.service`](/Users/lostar01/code/myvpn/deployments/systemd/myvpn-client.service)

Full install steps:

- [`deployments/systemd/README.md`](/Users/lostar01/code/myvpn/deployments/systemd/README.md)

## Protocol notes

- Frontend Xray carries a byte stream to backend over `VLESS + TLS + gRPC`.
- Handshake bytes: `MYVPN1` + raw 32-byte PSK.
- Data frames are AES-GCM encrypted with monotonic packet counters.
- Receiver enforces replay-window checks.

## Test

```bash
make test
```
