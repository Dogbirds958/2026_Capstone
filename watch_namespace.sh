
#!/usr/bin/env bash

set -u

CG="/sys/fs/cgroup/capstone-live-test"
INTERVAL=1

# 모니터링 전에 sudo 인증을 한 번 받아둠
sudo -v || exit 1

while true; do
    clear

    echo "========================================"
    echo " TERMINAL 2: NAMESPACE MONITOR"
    echo "========================================"
    echo

    HOST_PID_NS=$(readlink /proc/self/ns/pid)
    HOST_NET_NS=$(readlink /proc/self/ns/net)

    echo "=== HOST INFORMATION ==="
    echo "Host PID Namespace: $HOST_PID_NS"
    echo "Host NET Namespace: $HOST_NET_NS"
    echo

    echo "=== CONTAINER INFORMATION ==="

    FOUND=0

    if [ -f "$CG/cgroup.procs" ]; then
        PIDS=$(sudo -n cat "$CG/cgroup.procs" 2>/dev/null || true)

        for pid in $PIDS; do
            [ -d "/proc/$pid" ] || continue

            PID_NS=$(sudo -n readlink "/proc/$pid/ns/pid" 2>/dev/null || true)
            NET_NS=$(sudo -n readlink "/proc/$pid/ns/net" 2>/dev/null || true)

            [ -n "$PID_NS" ] || continue
            [ -n "$NET_NS" ] || continue

            # 호스트와 다른 Namespace를 가진 프로세스를 식별
            if [ "$PID_NS" != "$HOST_PID_NS" ] ||
               [ "$NET_NS" != "$HOST_NET_NS" ]; then

                echo "Container Host PID: $pid"
                echo "Container PID Namespace: $PID_NS"
                echo "Container NET Namespace: $NET_NS"
                echo

                [ "$PID_NS" != "$HOST_PID_NS" ] &&
                    echo "[PASS] PID Namespace separated"

                [ "$NET_NS" != "$HOST_NET_NS" ] &&
                    echo "[PASS] Network Namespace separated"

                FOUND=1
                break
            fi
        done
    fi

    if [ "$FOUND" -eq 0 ]; then
        echo "Waiting for isolated container process..."
    fi

    echo
    echo "Ctrl+C to stop monitoring."

    sleep "$INTERVAL"
done

