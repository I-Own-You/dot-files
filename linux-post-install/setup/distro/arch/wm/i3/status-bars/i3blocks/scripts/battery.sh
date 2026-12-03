#!/bin/bash

bat=$(ls -d /sys/class/power_supply/BAT* 2>/dev/null | head -n1)
[ -z "$bat" ] && exit 0

capacity=$(<"$bat/capacity")
status=$(<"$bat/status")

case "$status" in
    Charging|Full|"Not charging") plugged=1 ;;
    *) plugged=0 ;;
esac

if [ "$plugged" = 1 ]; then
    icon="󰂄"
elif [ "$capacity" -ge 80 ]; then icon="󰂊"
elif [ "$capacity" -ge 60 ]; then icon="󰢞"
elif [ "$capacity" -ge 40 ]; then icon="󰢝"
elif [ "$capacity" -ge 20 ]; then icon="󰂆"
else icon="󰢟"
fi

if [ "$plugged" = 1 ]; then
    color="#a6e3a1"
elif [ "$capacity" -le 10 ]; then
    color="#f38ba8"
elif [ "$capacity" -le 20 ]; then
    color="#fab387"
else
    color="#A0A0A0"
fi

echo "<span color=\"$color\">$icon $capacity%</span>"
