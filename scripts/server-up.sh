#!/usr/bin/env bash
set -euo pipefail

TUN_DEV="${TUN_DEV:-tun0}"
TUN_CIDR="${TUN_CIDR:-10.66.0.1/24}"
WAN_IF="${WAN_IF:-eth0}"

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
sysctl -w net.ipv4.ip_forward=1 >/dev/null

if command -v nft >/dev/null 2>&1; then
  nft list table ip myvpn >/dev/null 2>&1 || nft add table ip myvpn
  nft list chain ip myvpn postrouting >/dev/null 2>&1 || nft 'add chain ip myvpn postrouting { type nat hook postrouting priority 100; }'
  nft list chain ip myvpn forward >/dev/null 2>&1 || nft 'add chain ip myvpn forward { type filter hook forward priority 0; }'
  nft list chain ip myvpn input >/dev/null 2>&1 || nft 'add chain ip myvpn input { type filter hook input priority 0; }'
  nft add rule ip myvpn postrouting oifname "$WAN_IF" ip saddr 10.66.0.0/24 masquerade 2>/dev/null || true
  nft add rule ip myvpn forward iifname "$TUN_DEV" accept 2>/dev/null || true
  nft add rule ip myvpn forward oifname "$TUN_DEV" ct state related,established accept 2>/dev/null || true
else
  iptables -t nat -C POSTROUTING -s 10.66.0.0/24 -o "$WAN_IF" -j MASQUERADE 2>/dev/null || \
    iptables -t nat -A POSTROUTING -s 10.66.0.0/24 -o "$WAN_IF" -j MASQUERADE
  iptables -C FORWARD -i "$TUN_DEV" -j ACCEPT 2>/dev/null || iptables -A FORWARD -i "$TUN_DEV" -j ACCEPT
  iptables -C FORWARD -o "$TUN_DEV" -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || \
    iptables -A FORWARD -o "$TUN_DEV" -m state --state RELATED,ESTABLISHED -j ACCEPT
fi

echo "server network up: dev=$TUN_DEV cidr=$TUN_CIDR wan_if=$WAN_IF"
