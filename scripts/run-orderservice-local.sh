#!/usr/bin/env bash
# Run orderservice on the host against PostgreSQL in the cluster (fast edit → run).
#
# Prerequisites:
#   - kubectl context with the demo deployed (order-postgres Running)
#   - For hot reload: go install github.com/air-verse/air@latest
#
# Usage:
#   ./scripts/run-orderservice-local.sh
#   ORDER_HOT_RELOAD=1 ./scripts/run-orderservice-local.sh
#
# With local frontend (so traffic hits this process on :5250):
#   Terminal 1: ./scripts/run-orderservice-local.sh
#   Terminal 2: SKIP_ORDER_SERVICE_PF=1 ./scripts/run-frontend-local.sh
#
# Env:
#   KUBECTL_PF_NAMESPACE — kubectl namespace if not default / auto-detected
#   PORT — gRPC listen port (default 5250)
#   PG_LOCAL_PORT — local port for Postgres forward (default 5432)
#   ORDER_HOT_RELOAD=1 — use `air` to rebuild on .go changes (if installed)

set -eo pipefail

LOCAL_PORT="${PORT:-5250}"
PG_LOCAL_PORT="${PG_LOCAL_PORT:-5432}"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ORDER_DIR="$REPO_ROOT/src/orderservice"

resolve_kubectl_namespace() {
  if [[ -n "${KUBECTL_PF_NAMESPACE:-}" ]]; then
    KUBECTL_NS_ARGS=(-n "$KUBECTL_PF_NAMESPACE")
    echo "==> kubectl namespace: $KUBECTL_PF_NAMESPACE (KUBECTL_PF_NAMESPACE)"
    return 0
  fi
  if kubectl get svc order-postgres &>/dev/null; then
    KUBECTL_NS_ARGS=()
    echo "==> kubectl namespace: current context (svc/order-postgres found)"
    return 0
  fi
  local ns
  ns=$(kubectl get svc -A --no-headers 2>/dev/null | awk '$2 == "order-postgres" { print $1; exit }')
  if [[ -n "$ns" ]]; then
    KUBECTL_NS_ARGS=(-n "$ns")
    echo "==> kubectl namespace: $ns (auto-detected)"
    return 0
  fi
  echo "ERROR: svc/order-postgres not found. Deploy the stack first (e.g. skaffold run)."
  exit 1
}

wait_for_k8s_service() {
  local svc="$1"
  local max_sec="${2:-120}"
  local waited=0
  echo "==> Waiting for svc/$svc..."
  while (( waited < max_sec )); do
    if kubectl get svc "$svc" "${KUBECTL_NS_ARGS[@]}" &>/dev/null; then
      return 0
    fi
    sleep 2
    waited=$((waited + 2))
  done
  echo "ERROR: Timed out waiting for svc/$svc."
  exit 1
}

wait_for_tcp() {
  local port="$1"
  local max_sec="${2:-90}"
  local waited=0
  while (( waited < max_sec )); do
    if (echo >/dev/tcp/127.0.0.1/"$port") &>/dev/null; then
      return 0
    fi
    sleep 1
    waited=$((waited + 1))
  done
  return 1
}

PG_PF_PID=""
cleanup() {
  echo ""
  echo "Stopping Postgres port-forward..."
  if [[ -n "$PG_PF_PID" ]]; then
    kill "$PG_PF_PID" 2>/dev/null || true
    wait "$PG_PF_PID" 2>/dev/null || true
  fi
  echo "Done."
}
trap cleanup EXIT INT TERM

resolve_kubectl_namespace
wait_for_k8s_service order-postgres 120

echo "==> Port-forward: 127.0.0.1:${PG_LOCAL_PORT} -> svc/order-postgres:5432"
kubectl port-forward "${KUBECTL_NS_ARGS[@]}" --address 127.0.0.1 svc/order-postgres "${PG_LOCAL_PORT}:5432" &
PG_PF_PID=$!

if ! wait_for_tcp "$PG_LOCAL_PORT" 90; then
  echo "ERROR: Nothing listening on 127.0.0.1:${PG_LOCAL_PORT} (port-forward failed?)."
  exit 1
fi

export DATABASE_URL="postgres://orderservice:orderservice@127.0.0.1:${PG_LOCAL_PORT}/orderservice?sslmode=disable"
export PORT="$LOCAL_PORT"
export DISABLE_TRACING=1
export DISABLE_PROFILER=1
export DISABLE_STATS=1

cd "$ORDER_DIR"

if [[ "${ORDER_HOT_RELOAD:-}" == "1" ]] && command -v air >/dev/null 2>&1; then
  echo "==> orderservice hot reload (air) on 127.0.0.1:${LOCAL_PORT}"
  exec air
fi

if [[ "${ORDER_HOT_RELOAD:-}" == "1" ]]; then
  echo "WARNING: ORDER_HOT_RELOAD=1 but 'air' not in PATH."
  echo "  Install: go install github.com/air-verse/air@latest"
  echo "  Falling back to: go run ."
fi

echo "==> orderservice: go run . on 127.0.0.1:${LOCAL_PORT}"
echo "    Tip: ORDER_HOT_RELOAD=1 with air installed rebuilds on file save."
echo "    Keep this terminal open; Ctrl-C stops the server and Postgres forward."
exec go run .
