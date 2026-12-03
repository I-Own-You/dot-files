#!/bin/bash

while read -r key val _; do
    case $key in
        MemTotal:)     total=$val ;;
        MemAvailable:) avail=$val; break ;;
    esac
done < /proc/meminfo

used=$((total - avail))
percent=$((100 * used / total))

t_used=$(( (used  * 10 + 524288) / 1048576 ))
t_total=$(( (total * 10 + 524288) / 1048576 ))

text="${t_used%?}.${t_used: -1}G / ${t_total%?}.${t_total: -1}G (${percent}%)"

if   [ "$percent" -ge 90 ]; then color="#BF616A"
elif [ "$percent" -ge 75 ]; then color="#EBCB8B"
else color="#A3BE8C"
fi

echo "$text"
echo "${percent}%"
echo "$color"
