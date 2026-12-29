#!/usr/bin/env sh
# usage: ./user.sh [name] [port]
curl -i "localhost:${2:-8080}/users" --json "{\"name\": \"${1:-Ana}\"}"
