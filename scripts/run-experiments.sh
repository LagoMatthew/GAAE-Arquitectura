#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for cmd in k6 curl python3 docker; do command -v "$cmd" >/dev/null; done
mkdir -p results
experiment="${1:-all}"; reps="${REPS:-3}"; export VUS="${VUS:-80}"
case "$experiment" in all|cache|queue|breaker|bulkhead);;*) echo "Experimento inválido";exit 1;;esac
[[ "$reps" =~ ^[1-9][0-9]*$ && "$VUS" =~ ^[1-9][0-9]*$ ]]
if [[ "${CONFIRM_LAB_RESET:-}" != yes ]]; then echo 'Solo laboratorio: CONFIRM_LAB_RESET=yes bash scripts/run-experiments.sh all'; exit 1; fi
export COMPOSE_PROJECT_NAME=siga-experiment
cleanup(){ bash toxiproxy/setup-toxics.sh off || true; docker compose down --remove-orphans || true; }
trap cleanup EXIT
for exp in cache queue breaker bulkhead; do
 [[ "$experiment" == all || "$experiment" == "$exp" ]] || continue
 case "$exp" in cache) file=qs01-tramites;;queue) file=qs02-becas;;breaker) file=qs03-degradacion;;bulkhead) file=qs04-citas-picos;;esac
 for rep in $(seq 1 "$reps"); do
 for variant in baseline pattern; do
 export CACHE=0 QUEUE=0 BREAKER=0 BULKHEAD=0 ROUTE_STATUS=new ROUTE_HEALTH=new
 if [[ "$variant" == pattern ]]; then case "$exp" in cache) export CACHE=1;;queue) export QUEUE=1;;breaker) export BREAKER=1;;bulkhead) export BULKHEAD=1;;esac; fi
 docker compose down -v --remove-orphans
 docker compose up -d --build
 ready=0; for i in $(seq 1 90); do if curl -fsS http://localhost:8080/ready >/dev/null 2>&1; then ready=1;break;fi;sleep 2;done
 [[ "$ready" == 1 ]] || { docker compose logs; exit 1; }
 export RUN_ID="$exp-$variant-$rep"
 curl -fsS http://localhost:8080/lab/results > "results/$RUN_ID-before.json"
 python3 scripts/sample.py "$RUN_ID" "$QUEUE" & sampler=$!
 if [[ "$exp" == breaker ]]; then
   (sleep 15; echo "fault_on $(date -u +%FT%TZ)"; bash toxiproxy/setup-toxics.sh on; sleep 25; bash toxiproxy/setup-toxics.sh off; echo "fault_off $(date -u +%FT%TZ)") >"results/$RUN_ID-fault.log" 2>&1 & fault=$!
 fi
 export K6_WEB_DASHBOARD=true K6_WEB_DASHBOARD_EXPORT="results/$RUN_ID.html"
 rc=0; k6 run "k6/$file.js" >"results/$RUN_ID.log" 2>&1 || rc=$?
 echo "$rc" > "results/$RUN_ID-exit.txt"
 if [[ "$exp" == breaker ]]; then wait "$fault"; fi
 curl -fsS http://localhost:8080/lab/results > "results/$RUN_ID-after.json"
 if [[ "$QUEUE" == 1 ]]; then
   for i in $(seq 1 120); do
     curl -fsS -u lab:labpass http://localhost:15672/api/queues/%2F/scholarships > "results/$RUN_ID-queue.json" || break
     if python3 -c 'import json,sys; d=json.load(open(sys.argv[1]));sys.exit(0 if d.get("messages",1)==0 else 1)' "results/$RUN_ID-queue.json"; then break;fi
     sleep 2
   done
   curl -fsS http://localhost:8080/lab/results > "results/$RUN_ID-drained.json"
 fi
 kill "$sampler" 2>/dev/null || true;wait "$sampler" 2>/dev/null || true
 done;done
done
python3 scripts/summarize.py
