#!/bin/bash

warn="${WARN_PERCENT:-50}"
crit="${CRIT_PERCENT:-80}"
label="${LABEL:- }"
delay="${REFRESH_TIME:-1}"

read -r _ user nice system idle iowait irq softirq steal _ < /proc/stat
prev_used=$((user + nice + system + irq + softirq + steal))
prev_total=$((prev_used + idle + iowait))

while true; do
    sleep "$delay"
    read -r _ user nice system idle iowait irq softirq steal _ < /proc/stat
    used=$((user + nice + system + irq + softirq + steal))
    total=$((used + idle + iowait))

    dt=$((total - prev_total))
    percent=0
    [ "$dt" -gt 0 ] && percent=$((100 * (used - prev_used) / dt))

    if   [ "$percent" -ge "$crit" ]; then color="#E06C75"
    elif [ "$percent" -ge "$warn" ]; then color="#E5C07B"
    else color="#61AFEF"
    fi

    printf '%s<span color="%s">%3d%%</span>\n' "$label" "$color" "$percent"

    prev_used=$used
    prev_total=$total
done
