#!/bin/sh
# Собирает ArbuzApocalypse.exe для Windows (нужен Go 1.24+)
set -e
cd "$(dirname "$0")"
cp index.html launcher/game.html
cd launcher
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-H windowsgui -s -w" -o ../ArbuzApocalypse.exe .
echo "Готово: ArbuzApocalypse.exe"
