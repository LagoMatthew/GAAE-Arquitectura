#!/usr/bin/env bash
set -euo pipefail
url=http://localhost:8474/proxies/legacy/toxics
case "${1:-}" in
 on) curl -fsS -X POST "$url" -H 'Content-Type: application/json' -d '{"name":"slow","type":"latency","stream":"downstream","toxicity":1,"attributes":{"latency":1000,"jitter":0}}';;
 off) curl -sS -X DELETE "$url/slow" >/dev/null;;
 *) echo 'Uso: bash toxiproxy/setup-toxics.sh on|off'; exit 1;;
esac
