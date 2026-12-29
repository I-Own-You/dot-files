#!/usr/bin/env sh
# usage: ./user.sh [id] [port]
curl -i "localhost:${2:-8080}/users/${1:-1}"
