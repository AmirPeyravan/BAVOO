#!/usr/bin/env bash
set -euo pipefail

ROOT="/home/amirpeyravan/Desktop/BAVOO"
PG_PORT="${PG_PORT:-5433}"

PIDS=()
cleanup() {
  for p in "${PIDS[@]}"; do
    kill "$p" 2>/dev/null || true
  done
}
trap cleanup EXIT INT TERM

start_svc() {
  local name="$1"
  shift
  (cd "$ROOT/backend/services/$name" && env "$@" ./bin/api) &
  PIDS+=($!)
}

start_svc identity-service PORT=8081 APP_ENV=development DEV_OTP_MODE=true DATABASE_URL="postgres://identity_user:identity_pass@127.0.0.1:${PG_PORT}/identity_db?sslmode=disable" REDIS_URL="redis://127.0.0.1:6379/0" NATS_URL="nats://127.0.0.1:4222"
sleep 1
start_svc passenger-service PORT=8082 DATABASE_URL="postgres://passenger_user:passenger_pass@127.0.0.1:${PG_PORT}/passenger_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222"
start_svc driver-service PORT=8083 DATABASE_URL="postgres://driver_user:driver_pass@127.0.0.1:${PG_PORT}/driver_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222"
start_svc location-service PORT=8086 DATABASE_URL="postgres://location_user:location_pass@127.0.0.1:${PG_PORT}/location_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" REDIS_URL="redis://127.0.0.1:6379/2" NATS_URL="nats://127.0.0.1:4222"
start_svc pricing-service PORT=8087 DATABASE_URL="postgres://pricing_user:pricing_pass@127.0.0.1:${PG_PORT}/pricing_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" LOCATION_URL="http://127.0.0.1:8086"
start_svc ride-service PORT=8084 DATABASE_URL="postgres://ride_user:ride_pass@127.0.0.1:${PG_PORT}/ride_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222" PRICING_URL="http://127.0.0.1:8087" DRIVER_URL="http://127.0.0.1:8083"
start_svc dispatch-service PORT=8085 DATABASE_URL="postgres://dispatch_user:dispatch_pass@127.0.0.1:${PG_PORT}/dispatch_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" REDIS_URL="redis://127.0.0.1:6379/1" NATS_URL="nats://127.0.0.1:4222" LOCATION_URL="http://127.0.0.1:8086" DRIVER_URL="http://127.0.0.1:8083"
start_svc payment-wallet-service PORT=8088 DATABASE_URL="postgres://payment_user:payment_pass@127.0.0.1:${PG_PORT}/payment_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222"
start_svc notification-service PORT=8089 DATABASE_URL="postgres://notification_user:notification_pass@127.0.0.1:${PG_PORT}/notification_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222"
start_svc operations-service PORT=8090 DATABASE_URL="postgres://operations_user:operations_pass@127.0.0.1:${PG_PORT}/operations_db?sslmode=disable" JWKS_URL="http://127.0.0.1:8081/.well-known/jwks.json" NATS_URL="nats://127.0.0.1:4222"

wait
