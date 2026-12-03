#!/bin/bash

LAN_ICON="󰈀"
WIFI_ICON=""
DISCON_ICON="󰌙"

LAN_COLOR="#EBCB8B"
WIFI_COLOR="#81A1C1"
DISCON_COLOR="#BF616A"

out=$(ip -4 route get 1.1.1.1 2>/dev/null)

dev="" ip=""
[[ $out =~ dev\ ([^\ ]+) ]] && dev=${BASH_REMATCH[1]}
[[ $out =~ src\ ([^\ ]+) ]] && ip=${BASH_REMATCH[1]}

if [ -z "$dev" ] || [ -z "$ip" ]; then
    echo "$DISCON_ICON Disconnected"
    echo "$DISCON_ICON"
    echo "$DISCON_COLOR"
elif [ -d "/sys/class/net/$dev/wireless" ]; then
    echo "$WIFI_ICON $ip"
    echo "$WIFI_ICON"
    echo "$WIFI_COLOR"
else
    echo "$LAN_ICON $ip"
    echo "$LAN_ICON"
    echo "$LAN_COLOR"
fi
