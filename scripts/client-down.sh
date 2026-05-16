#!/usr/bin/env bash
set -euo pipefail

TUN_DEV="${TUN_DEV:-tun1}"
VPN_SUBNET="${VPN_SUBNET:-10.66.0.0/24}"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "must run as root"
  exit 1
fi

ip route del "$VPN_SUBNET" dev "$TUN_DEV" 2>/dev/null || true
ip link set dev "$TUN_DEV" down 2>/dev/null || true

echo "client network down: dev=$TUN_DEV"
