#!/usr/bin/env bash
set -euo pipefail
base=http://localhost:8080
curl -fsS "$base/ready"
curl -fsS "$base/api/tramites?id=smoke"
id="smoke-$(date +%s)-$RANDOM"
curl -fsS -H 'Content-Type: application/json' -d '{"id":"'"$id"'","document":"synthetic"}' "$base/api/becas"
ok=0
for i in $(seq 1 30); do if curl -fsS "$base/api/becas/$id"; then ok=1;break; fi; sleep 1; done
[[ "$ok" == 1 ]]
payload='{"slot":"'"$id"'","student":"synthetic"}'
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for i in $(seq 1 12); do
 (curl -sS -o /dev/null -w '%{http_code}\n' -H 'Content-Type: application/json' -d "$payload" "$base/api/citas" > "$tmp/$i") &
done
wait
codes=$(cat "$tmp/"*)
[[ $(grep -c '^201$' <<<"$codes") == 1 && $(grep -c '^409$' <<<"$codes") == 11 ]]
echo 'Reserva única verificada: 1 creación, 11 conflictos'
