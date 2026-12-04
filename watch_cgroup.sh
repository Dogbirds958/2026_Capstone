#!/usr/bin/env bash
set -euo pipefail
CG=/sys/fs/cgroup/capstone-live-test
while true; do
  clear
  echo '=== TERMINAL 3: CGROUP MONITOR ==='
  if [[ -d "$CG" ]]; then
    for name in cpu.max memory.max memory.current pids.max pids.current cgroup.procs; do
      printf '\n%s:\n' "$name"
      cat "$CG/$name" 2>/dev/null || echo '(unavailable)'
    done
  else
    echo; echo 'Waiting for live container...'
  fi
  echo; echo 'Ctrl+C to stop monitoring.'
  sleep 0.5
done
