#!/bin/bash

while read -r key val _; do
    case $key in
        SwapTotal:) total=$val ;;
        SwapFree:)  free=$val; break ;;
    esac
done < /proc/meminfo

if [ "${total:-0}" -eq 0 ]; then
    echo "No Swap"
    echo "No Swap"
    echo "#A0A0A0"
    exit 0
fi

used=$((total - free))
percent=$((100 * used / total))

# kB -> десятые доли GiB с округлением
t_used=$(( (used  * 10 + 524288) / 1048576 ))
t_total=$(( (total * 10 + 524288) / 1048576 ))

printf -v text '%d.%dG / %d.%dG (%d%%)' \
    $((t_used/10)) $((t_used%10)) $((t_total/10)) $((t_total%10)) "$percent"

if   [ "$percent" -ge 80 ]; then color="#BF616A"
elif [ "$percent" -ge 50 ]; then color="#EBCB8B"
else color="#A3BE8C"
fi

echo "$text"
echo "${percent}%"
echo "$color"
