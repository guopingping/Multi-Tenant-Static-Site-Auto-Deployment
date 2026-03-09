#!/usr/bin/env bash
set -euo pipefail

API="http://localhost:8000"
DOMAIN="deeplumen.me"
SAMPLE_ZIP="./sample-site/demo.zip"

echo "=== Multi-Tenant Static Site Deployment Demo (Go) ==="
echo

echo "--- Health check ---"
curl -s "$API/health" | python3 -m json.tool
echo

echo "--- Deploy site for tenant 'user1' ---"
curl -s -X POST "$API/deploy" \
  -F "tenant=user1" \
  -F "site_package=@$SAMPLE_ZIP" | python3 -m json.tool
echo

echo "--- Deploy site for tenant 'user2' ---"
curl -s -X POST "$API/deploy" \
  -F "tenant=user2" \
  -F "site_package=@$SAMPLE_ZIP" | python3 -m json.tool
echo

echo "--- List all sites ---"
curl -s "$API/sites" | python3 -m json.tool
echo

echo "--- Access user1 site ---"
curl -s "http://user1.$DOMAIN/"
echo
echo

echo "--- Access user2 site ---"
curl -s "http://user2.$DOMAIN/"
echo
echo

echo "--- Redeploy user1 (should return status: updated) ---"
curl -s -X POST "$API/deploy" \
  -F "tenant=user1" \
  -F "site_package=@$SAMPLE_ZIP" | python3 -m json.tool
echo

echo "--- Delete user1 ---"
curl -s -o /dev/null -w "HTTP %{http_code}\n" -X DELETE "$API/sites/user1"
echo

echo "--- user1 site should now return 404 ---"
curl -s -o /dev/null -w "HTTP %{http_code}\n" "http://user1.$DOMAIN/"
echo

echo "--- List remaining sites ---"
curl -s "$API/sites" | python3 -m json.tool
echo

echo "=== Demo complete ==="
