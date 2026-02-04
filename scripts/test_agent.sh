#!/bin/bash

# verification_script.sh
# Run this on your EC2 instance to verify Visblaze Agent is working

BASE_URL="http://localhost:8080/api/v1"

echo "----------------------------------------"
echo "🔍 Visblaze Agent Verification"
echo "----------------------------------------"

# 1. Check Service Status
if systemctl is-active --quiet visblaze; then
    echo "✅ Service Status: RUNNING"
else
    echo "❌ Service Status: STOPPED or NOT FOUND"
    echo "   (Try: sudo systemctl status visblaze)"
fi

echo ""

# 2. Check Host Info
echo "📡 Checking Host Info..."
HOST_HTTP_CODE=$(curl -s -o /tmp/visblaze_host.json -w "%{http_code}" "$BASE_URL/host")
if [ "$HOST_HTTP_CODE" -eq 200 ]; then
    HOSTNAME=$(cat /tmp/visblaze_host.json | jq -r '.hostname')
    OS=$(cat /tmp/visblaze_host.json | jq -r '.os')
    echo "✅ Host API Accessible"
    echo "   Hostname: $HOSTNAME"
    echo "   OS: $OS"
else
    echo "❌ Host API Failed (Code: $HOST_HTTP_CODE)"
fi

echo ""

# 3. Check CIS Results
echo "🛡️  Checking CIS Benchmarks..."
CIS_HTTP_CODE=$(curl -s -o /tmp/visblaze_cis.json -w "%{http_code}" "$BASE_URL/cis")
if [ "$CIS_HTTP_CODE" -eq 200 ]; then
    TOTAL_CHECKS=$(cat /tmp/visblaze_cis.json | jq '. | length')
    PASS_CHECKS=$(cat /tmp/visblaze_cis.json | jq '[.[] | select(.status=="PASS")] | length')
    FAIL_CHECKS=$(cat /tmp/visblaze_cis.json | jq '[.[] | select(.status=="FAIL")] | length')
    
    echo "✅ CIS Data Retrieved"
    echo "   Total Checks: $TOTAL_CHECKS"
    echo "   Passed: $PASS_CHECKS"
    echo "   Failed: $FAIL_CHECKS"
else
    echo "❌ CIS API Failed (Code: $CIS_HTTP_CODE)"
fi

echo ""

# 4. Check Packages
echo "📦 Checking Package Collection..."
PKG_HTTP_CODE=$(curl -s -o /tmp/visblaze_pkg.json -w "%{http_code}" "$BASE_URL/packages")
if [ "$PKG_HTTP_CODE" -eq 200 ]; then
    PKG_COUNT=$(cat /tmp/visblaze_pkg.json | jq '. | length')
    echo "✅ Package Data Retrieved"
    echo "   Total Installed Packages Detected: $PKG_COUNT"
else
    echo "❌ Package API Failed (Code: $PKG_HTTP_CODE)"
fi

echo "----------------------------------------"
echo "Done."
