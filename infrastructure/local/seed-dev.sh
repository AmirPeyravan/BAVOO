#!/usr/bin/env bash
set -euo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8080}"

echo "Waiting for gateway..."
for i in $(seq 1 30); do
  if curl -fsS "$GATEWAY_URL/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

echo "Seeding approved demo driver (+15550109999)..."
OTP_RESP=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/identity/otp/request" \
  -H "Content-Type: application/json" \
  -d '{"phone_e164":"+15550109999"}')
DEV_OTP=$(echo "$OTP_RESP" | grep -o '"dev_otp":"[^"]*"' | cut -d'"' -f4)

VERIFY_RESP=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/identity/otp/verify" \
  -H "Content-Type: application/json" \
  -d "{\"phone_e164\":\"+15550109999\",\"code\":\"${DEV_OTP}\"}")
TOKEN=$(echo "$VERIFY_RESP" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

# Enroll driver role
ENROLL_RESP=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/identity/driver-role/enroll" \
  -H "Authorization: Bearer $TOKEN")
TOKEN=$(echo "$ENROLL_RESP" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

# Submit driver application
APP_RESP=$(curl -fsS -X POST "$GATEWAY_URL/api/v1/drivers/applications" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Alex Mercer","phone_e164":"+15550109999","service_type_code":"standard","make":"Toyota","model":"Camry","model_year":2024,"color":"Pearl White","plate_number":"BAV-402"}')

echo "Demo driver seeded: $APP_RESP"
echo "Note: To approve the driver as an onboarding agent, grant driver_onboarding_agent or approve via DB/API."
