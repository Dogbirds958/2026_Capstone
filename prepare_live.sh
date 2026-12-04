#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$(realpath "$0")")"
python3 - <<'PY'
import json, re, sys
from pathlib import Path
src = Path('config.cgroup.json')
if not src.is_file():
    sys.exit('[ERROR] config.cgroup.json not found. Place scripts in project root.')
cfg = json.loads(src.read_text(encoding='utf-8'))
command = cfg.get('command')
if not isinstance(command, list) or not all(isinstance(s, str) for s in command):
    sys.exit('[ERROR] Expected a string array in config.cgroup.json: "command".')
count = 0
new_command = []
for arg in command:
    updated, n = re.subn(r'(?<!\S)(?:/bin/busybox\s+)?sleep\s+30(?!\S)', '/bin/busybox sleep 300', arg)
    count += n
    new_command.append(updated)
if count != 1:
    sys.exit(f'[ERROR] Expected exactly one "sleep 30" command, found {count}. Original configuration unchanged.')
cfg['command'] = new_command
cfg['container_id'] = 'capstone-live-test'
Path('config.live.json').write_text(json.dumps(cfg, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
print('[OK] Created config.live.json (container_id=capstone-live-test, sleep 300)')
print('Live command:', cfg['command'])
PY
