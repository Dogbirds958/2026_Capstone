#!/bin/bash
set -euo pipefail

# 실행 전 터미널 설정 백업
ORIGINAL_STTY=$(stty -g 2>/dev/null || true)

# 스크립트 종료 시 원래 설정 복원
restore_terminal() {
    if [ -n "$ORIGINAL_STTY" ]; then
        stty "$ORIGINAL_STTY" 2>/dev/null || true
    fi
}

trap restore_terminal EXIT

# 컨테이너 실행 이후 터미널 출력 복구
reset_terminal_output() {
    stty sane 2>/dev/null || true
}

# ==========================================
# Capstone Security Demonstration
# PHI Masking -> Container -> Isolation
# ==========================================

# 프로젝트 폴더로 이동
cd "$(dirname "$0")"

# sudo 권한 확인
sudo -v

# 실행 파일 확인
if [ ! -x "./bin/capstone-demo" ] ||
   [ ! -x "./bin/capstone-runtime" ]; then
    echo "[FAIL] Runtime or demo executable not found."
    exit 1
fi

echo "========================================"
echo "     CAPSTONE SECURITY DEMONSTRATION"
echo "========================================"


# ==========================================
# STEP 1: PHI Masking & Container Handoff
# ==========================================

echo ""
echo "========================================"
echo " STEP 1: PHI MASKING & HANDOFF"
echo "========================================"

PATIENT_TEXT="환자명: 홍길동, 전화번호: 010-1234-5678"

echo ""
echo "[BEFORE] Original Medical Data"
echo "$PATIENT_TEXT"

echo ""
echo "[INFO] PHI Detection & Masking"

# 프로그램 실행 결과 저장
DEMO_OUTPUT=$(
    printf '%s\n\n' "$PATIENT_TEXT" |
    sudo ./bin/capstone-demo
)

# 입력 대기 문구와 불필요한 안내 제거
printf '%s\n' "$DEMO_OUTPUT" |
    sed -e '/^=== Step 2:/d' \
        -e '/^Enter fictional patient text/d' \
        -e 's/^patient> //' \
        -e '/^\[NOTE\]/d' \
        -e '/^patient>$/d'

echo ""

if printf '%s\n' "$DEMO_OUTPUT" |
    grep -Fq '[PASS] Container received exactly the masked text'; then

    echo "[PASS] PHI masking and container handoff completed"

else
    echo "[FAIL] PHI masking or container handoff failed"
    exit 1
fi

echo ""
echo "========================================"
echo " STEP 2: NAMESPACE ISOLATION"
echo "========================================"

echo "[INFO] Host information"
echo "Hostname: $(hostname)"
echo "Host PID Namespace: $(readlink /proc/self/ns/pid)"
echo "Host NET Namespace: $(readlink /proc/self/ns/net)"

echo ""
echo "[INFO] Container information"

sudo env \
    MINI_CONTAINER_CONFIG="$PWD/config.isolation.json" \
    MINI_CONTAINER_RAW_OUTPUT=1 \
    ./bin/capstone-runtime


echo ""
echo "========================================"
echo " STEP 3: FILESYSTEM ISOLATION"
echo "========================================"

HOST_TEST_FILE="/tmp/capstone-host-secret.txt"

# 기존 파일이 있으면 재사용
if [ -f "$HOST_TEST_FILE" ]; then
    echo "[PASS] Host test file exists"
else
    echo "[INFO] Creating host test file"

    printf '%s\n' "HOST_ONLY_TEST_12345" \
        > "$HOST_TEST_FILE"

    echo "[PASS] Host test file created"
fi

echo ""
echo "[INFO] Checking filesystem isolation"

sudo env \
    MINI_CONTAINER_CONFIG="$PWD/config.filesystem.json" \
    MINI_CONTAINER_RAW_OUTPUT=1 \
    ./bin/capstone-runtime


echo ""
echo "========================================"
echo " STEP 4: CGROUP RESOURCE LIMITS"
echo "========================================"

echo "[INFO] Starting container for Cgroup test"

CGROUP_LOG=$(mktemp)

sudo env \
    MINI_CONTAINER_CONFIG="$PWD/config.cgroup.json" \
    MINI_CONTAINER_RAW_OUTPUT=1 \
    ./bin/capstone-runtime > "$CGROUP_LOG" 2>&1 &

RUNTIME_PID=$!

# Cgroup 생성 대기
CG="/sys/fs/cgroup/capstone-cgroup-test"
FOUND=0

for i in $(seq 1 30); do
    if sudo test -f "$CG/cpu.max"; then
        FOUND=1
        break
    fi

    sleep 0.2
done

if [ "$FOUND" -eq 0 ]; then
    echo "[FAIL] Cgroup was not created"
    wait "$RUNTIME_PID" || true
    exit 1
fi

echo ""
echo "=== Cgroup Limits ==="

reset_terminal_output

echo ""
echo "CPU Limit:"
sudo cat "$CG/cpu.max"

echo ""
echo "Memory Limit:"
sudo cat "$CG/memory.max"

echo ""
echo "Process Limit:"
sudo cat "$CG/pids.max"

echo ""
echo "Registered Processes:"
sudo cat "$CG/cgroup.procs"

echo ""
echo "Memory Events:"
sudo cat "$CG/memory.events"

# 컨테이너 실행 종료 대기
wait "$RUNTIME_PID"

echo ""
echo "=== Container Exection Log ==="
cat "$CGROUP_LOG"

rm -f "$CGROUP_LOG"

# ==========================================
# Final Result
# ==========================================

echo ""
echo "========================================"
echo "     DEMONSTRATION FINISHED"
echo "========================================"

echo ""
echo "[INFO] All demonstration steps executed."
echo "[INFO] Review individual PASS results."
echo ""
