#!/usr/bin/env bash
set -euo pipefail

TUN_DEV="${TUN_DEV:-tun1}"
TUN_CIDR="${TUN_CIDR:-10.66.0.2/24}"
VPN_SUBNET="${VPN_SUBNET:-10.66.0.0/24}"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "must run as root"
  exit 1
fi

if ! ip link show "$TUN_DEV" >/dev/null 2>&1; then
  if command -v ip >/dev/null 2>&1; then
    echo "creating tun device $TUN_DEV"
    ip tuntap add dev "$TUN_DEV" mode tun
  else
    echo "ip command not found; cannot create $TUN_DEV"
    exit 1
  fi
fi

ip addr replace "$TUN_CIDR" dev "$TUN_DEV"
ip link set dev "$TUN_DEV" mtu 1400 up
ip route replace "$VPN_SUBNET" dev "$TUN_DEV"

echo "client network up: dev=$TUN_DEV cidr=$TUN_CIDR route=$VPN_SUBNET"
