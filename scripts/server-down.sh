#!/usr/bin/env bash
set -euo pipefail

TUN_DEV="${TUN_DEV:-tun0}"
WAN_IF="${WAN_IF:-eth0}"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "must run as root"
  exit 1
fi

if command -v nft >/dev/null 2>&1; then
  nft delete table ip myvpn 2>/dev/null || true
else
  iptables -t nat -D POSTROUTING -s 10.66.0.0/24 -o "$WAN_IF" -j MASQUERADE 2>/dev/null || true
  iptables -D FORWARD -i "$TUN_DEV" -j ACCEPT 2>/dev/null || true
  iptables -D FORWARD -o "$TUN_DEV" -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || true
fi

ip link set dev "$TUN_DEV" down 2>/dev/null || true
echo "server network down: dev=$TUN_DEV"
