#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$(realpath "$0")")"
if [[ ! -x ./bin/capstone-runtime ]]; then echo '[ERROR] Build bin/capstone-runtime first.'; exit 1; fi
if [[ ! -f config.live.json ]]; then ./prepare_live.sh; fi
echo '===================================================='
echo ' LIVE CONTAINER — RUNS FOR UP TO 5 MIN; WAIT FOR EXIT'
echo '===================================================='
echo 'Look at Terminal 2 (namespaces) and 3 (cgroup).'
sudo env MINI_CONTAINER_CONFIG="$PWD/config.live.json" MINI_CONTAINER_RAW_OUTPUT=1 ./bin/capstone-runtime
