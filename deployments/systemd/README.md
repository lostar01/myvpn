# systemd deployment

## Install layout

- `/opt/myvpn/bin/myvpn-server`
- `/opt/myvpn/bin/myvpn-client`
- `/opt/myvpn/scripts/*.sh`
- `/etc/myvpn/config.yaml`
- `/etc/myvpn/config.client.yaml`
- `/etc/systemd/system/myvpn-server.service`
- `/etc/systemd/system/myvpn-client.service`

## Install commands

```bash
sudo mkdir -p /opt/myvpn/bin /opt/myvpn/scripts /etc/myvpn
sudo cp bin/myvpn-server /opt/myvpn/bin/
sudo cp bin/myvpn-client /opt/myvpn/bin/
sudo cp scripts/*.sh /opt/myvpn/scripts/
sudo cp config.yaml /etc/myvpn/config.yaml
sudo cp config.client.yaml /etc/myvpn/config.client.yaml
sudo cp deployments/systemd/myvpn-server.service /etc/systemd/system/
sudo cp deployments/systemd/myvpn-client.service /etc/systemd/system/
```

## Enable/start

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now myvpn-server
sudo systemctl enable --now myvpn-client
```

## Verify

```bash
sudo systemctl status myvpn-server --no-pager
sudo systemctl status myvpn-client --no-pager
ip addr show tun0
ip addr show tun1
```

## Hardening profile

Units include least-privilege directives:

- `CapabilityBoundingSet` and `AmbientCapabilities` scoped to networking caps only
- `ProtectSystem=full`, `ProtectHome=true`, `PrivateTmp=true`
- `RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK`
- `RestrictSUIDSGID=true`, `RestrictNamespaces=true`, `LockPersonality=true`

If your distro/kernel blocks required network operations, relax hardening one directive at a time and check:

```bash
sudo journalctl -u myvpn-server -n 100 --no-pager
sudo journalctl -u myvpn-client -n 100 --no-pager
```

## Customize

Edit service unit environment values as needed:

- `WAN_IF` for server egress interface
- `TUN_DEV` / `TUN_CIDR`
- `VPN_SUBNET` on client
- `MYVPN_CONFIG` path
