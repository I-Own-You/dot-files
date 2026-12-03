#!/bin/bash

SINK=@DEFAULT_AUDIO_SINK@

# lmb - mute
# rmb - volume control
# wheen/touchpad - sound up/down
case $BLOCK_BUTTON in
    1) wpctl set-mute "$SINK" toggle ;;
    3) setsid -f pavucontrol >/dev/null 2>&1 ;;
    4) wpctl set-volume -l 1.0 "$SINK" 5%+ ;;
    5) wpctl set-volume "$SINK" 5%- ;;
esac

read -r _ v flag < <(wpctl get-volume "$SINK" 2>/dev/null)
[ -z "$v" ] && exit 0

# "0.45" -> 45
vol=$((10#${v/./}))

warn=70
crit=90

if [ "$flag" = "[MUTED]" ]; then
    icon=" "
    color="#7B6FA4"
else
    if   [ "$vol" -ge 60 ]; then icon=" "
    elif [ "$vol" -ge 20 ]; then icon=" "
    else icon=" "
    fi

    if   [ "$vol" -ge "$crit" ]; then color="#E06C75"
    elif [ "$vol" -ge "$warn" ]; then color="#E5C38F"
    else color="#61AFEF"
    fi
fi

echo "$icon $vol%"
echo "$icon $vol%"
echo "$color"
