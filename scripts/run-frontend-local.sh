#!/usr/bin/env bash
# Run the frontend service locally against backend services in K8s.
# Usage: ./scripts/run-frontend-local.sh [port]
#
# Prerequisites: kubectl configured with a context that has the demo deployed.
# Ctrl-C to stop everything (frontend + all port-forwards).
#
# Optional: KUBECTL_PF_NAMESPACE — kubectl -n <ns> for all port-forwards.
# If unset, the script uses the current context namespace, or auto-detects a
# namespace that has svc/currencyservice (works when Skaffold deploys elsewhere).

set -eo pipefail

LOCAL_PORT="${1:-8080}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
FRONTEND_DIR="$REPO_ROOT/src/frontend"

resolve_kubectl_namespace() {
  if [[ -n "${KUBECTL_PF_NAMESPACE:-}" ]]; then
    KUBECTL_NS_ARGS=(-n "$KUBECTL_PF_NAMESPACE")
    echo "==> Port-forward namespace: $KUBECTL_PF_NAMESPACE (from KUBECTL_PF_NAMESPACE)"
    return 0
  fi
  if kubectl get svc currencyservice &>/dev/null; then
    KUBECTL_NS_ARGS=()
    echo "==> Port-forward namespace: current kubectl context (svc/currencyservice found)"
    return 0
  fi
  local ns
  ns=$(kubectl get svc -A --no-headers 2>/dev/null | awk '$2 == "currencyservice" { print $1; exit }')
  if [[ -n "$ns" ]]; then
    KUBECTL_NS_ARGS=(-n "$ns")
    echo "==> Port-forward namespace: $ns (auto-detected; set KUBECTL_PF_NAMESPACE to override)"
    return 0
  fi
  echo "ERROR: svc/currencyservice not found. Start backends first, e.g. skaffold dev"
  exit 1
}

wait_for_k8s_service() {
  local svc="$1"
  local max_sec="${2:-240}"
  local waited=0
  echo "==> Waiting for svc/$svc (pods may still be starting)..."
  while (( waited < max_sec )); do
    if kubectl get svc "$svc" "${KUBECTL_NS_ARGS[@]}" &>/dev/null; then
      return 0
    fi
    sleep 2
    waited=$((waited + 2))
  done
  echo "ERROR: Timed out after ${max_sec}s waiting for svc/$svc."
  exit 1
}

port_listening() {
  local port="$1"
  (echo >/dev/tcp/127.0.0.1/"$port") &>/dev/null
}

wait_for_homepage_ports() {
  # Home handler needs catalog, currency, and cart before the page can render.
  local ports=(3550 7000 7070)
  local max_sec="${1:-180}"
  local waited=0
  echo "==> Waiting for local port-forwards (127.0.0.1:3550, :7000, :7070)..."
  while (( waited < max_sec )); do
    local ok=1
    for p in "${ports[@]}"; do
      if ! port_listening "$p"; then
        ok=0
        break
      fi
    done
    if [[ "$ok" -eq 1 ]]; then
      echo "    Critical port-forwards are accepting connections."
      return 0
    fi
    sleep 1
    waited=$((waited + 1))
  done
  echo ""
  echo "ERROR: Port-forwards did not become ready within ${max_sec}s."
  echo "  - Ensure skaffold dev is running and pods are Ready: kubectl get pods ${KUBECTL_NS_ARGS[*]}"
  echo "  - Port-forward log: tail -80 $PF_LOG"
  echo ""
  exit 1
}

resolve_kubectl_namespace
wait_for_k8s_service currencyservice 240

PF_PIDS=""
PF_LOG="${TMPDIR:-/tmp}/run-frontend-local-pf-$$.log"
: >"$PF_LOG"

cleanup() {
  echo ""
  echo "Stopping port-forwards..."
  for pid in $PF_PIDS; do
    kill "$pid" 2>/dev/null || true
  done
  wait 2>/dev/null
  echo "Done."
}
trap cleanup EXIT INT TERM

# Recommendation service uses K8s port 8080 which clashes with the frontend
# listen port, so we forward it to a different local port.
RECO_LOCAL_PORT=8085

# When developing orderservice on the host (./scripts/run-orderservice-local.sh), set
# SKIP_ORDER_SERVICE_PF=1 so 127.0.0.1:5250 is not bound to the cluster pod.
SERVICES="productcatalogservice:3550:3550
currencyservice:7000:7000
cartservice:7070:7070
recommendationservice:8080:$RECO_LOCAL_PORT
checkoutservice:5050:5050
shippingservice:50051:50051
adservice:9555:9555
authservice:5150:5150"
if [[ "${SKIP_ORDER_SERVICE_PF:-}" != "1" ]]; then
  SERVICES="${SERVICES}"$'\n'"orderservice:5250:5250"
else
  echo "==> SKIP_ORDER_SERVICE_PF=1: orderservice must listen on 127.0.0.1:5250 (e.g. ./scripts/run-orderservice-local.sh)"
fi

echo "==> Setting up port-forwards to backend services..."
for entry in $SERVICES; do
  svc="${entry%%:*}"
  rest="${entry#*:}"
  k8s_port="${rest%%:*}"
  local_port="${rest#*:}"
  # Use --address 127.0.0.1 (not host:local:remote — that form is invalid and forwards fail silently).
  kubectl port-forward "${KUBECTL_NS_ARGS[@]}" --address 127.0.0.1 "svc/$svc" "$local_port:$k8s_port" >>"$PF_LOG" 2>&1 &
  PF_PIDS="$PF_PIDS $!"
  echo "    $svc  127.0.0.1:$local_port -> svc/$svc:$k8s_port"
done

sleep 2
echo "==> Port-forwards ready (IPv4 only — matches *_SERVICE_ADDR below)."

warn_if_port_closed() {
  local port="$1"
  local app="$2"
  if ! (echo >/dev/tcp/127.0.0.1/"$port") &>/dev/null; then
    echo ""
    echo "WARNING: 127.0.0.1:$port ($app) is not accepting connections."
    echo "  - Pod must be Running: kubectl get pods -l app=$app"
    echo "  - Namespace: export KUBECTL_PF_NAMESPACE=... if not using default"
    echo "  - Port-forward log: tail -40 $PF_LOG"
    echo ""
  fi
}

# If any forward failed (pod not Running, wrong namespace, etc.), TCP connect here fails.
# Symptom when skipped: frontend shows "connection refused" to 127.0.0.1:<port>.
warn_if_port_closed 3550 productcatalogservice
warn_if_port_closed 7000 currencyservice
warn_if_port_closed 7070 cartservice
warn_if_port_closed 8085 recommendationservice
warn_if_port_closed 5050 checkoutservice
warn_if_port_closed 50051 shippingservice
warn_if_port_closed 9555 adservice
warn_if_port_closed 5150 authservice
if [[ "${SKIP_ORDER_SERVICE_PF:-}" == "1" ]]; then
  if ! (echo >/dev/tcp/127.0.0.1/5250) &>/dev/null; then
    echo ""
    echo "WARNING: 127.0.0.1:5250 (local orderservice) is not accepting connections."
    echo "  - Run in another terminal: ./scripts/run-orderservice-local.sh"
    echo ""
  fi
else
  warn_if_port_closed 5250 orderservice
fi

echo ""
echo "==> Starting frontend on http://127.0.0.1:$LOCAL_PORT"
echo "    Keep THIS terminal open: port-forwards die if you run only \"go run .\" elsewhere."
echo "    Edit Go/templates, then Ctrl-C and re-run to see changes."
echo ""

cd "$FRONTEND_DIR"
exec env \
  PORT="$LOCAL_PORT" \
  LISTEN_ADDR="127.0.0.1" \
  PRODUCT_CATALOG_SERVICE_ADDR="127.0.0.1:3550" \
  CURRENCY_SERVICE_ADDR="127.0.0.1:7000" \
  CART_SERVICE_ADDR="127.0.0.1:7070" \
  RECOMMENDATION_SERVICE_ADDR="127.0.0.1:$RECO_LOCAL_PORT" \
  CHECKOUT_SERVICE_ADDR="127.0.0.1:5050" \
  SHIPPING_SERVICE_ADDR="127.0.0.1:50051" \
  AD_SERVICE_ADDR="127.0.0.1:9555" \
  AUTH_SERVICE_ADDR="127.0.0.1:5150" \
  ORDER_SERVICE_ADDR="127.0.0.1:5250" \
  DISABLE_TRACING=1 \
  DISABLE_PROFILER=1 \
  go run .
