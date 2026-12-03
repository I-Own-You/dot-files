#!/bin/bash

show() {
    case $1 in
        ru*) echo '<span color="#61AFEF">󰌌 RU</span>' ;;
        *)   echo '<span color="#61AFEF">󰌌 US</span>' ;;
    esac
}

show "$(xkb-switch -p)"

stdbuf -oL xkb-switch -W | while read -r layout; do
    show "$layout"
done
