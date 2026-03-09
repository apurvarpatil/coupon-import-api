#!/bin/bash

# Coupon Import API Test Script
# This script demonstrates how to test the API endpoints

echo "🚀 Testing Coupon Import API"
echo "======================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 1. Health Check
echo "1️⃣ Testing Health Check Endpoint..."
curl -s http://localhost:8080/health | jq .
echo -e "\n"

# 2. Hello Endpoint
echo "2️⃣ Testing Hello Endpoint..."
curl -s http://localhost:8080/coupon-import-api/v1/hello | jq .
echo -e "\n"

# 3. Create Import with Valid Data
echo "3️⃣ Testing Valid CSV Import..."
echo -e "${GREEN}Uploading sample_coupons.csv (all valid records)${NC}"
IMPORT_RESPONSE=$(curl -s -X POST \
  http://localhost:8080/coupon-import-api/v1/imports \
  -H "Content-Type: multipart/form-data" \
  -F "file=@sample_coupons.csv")

echo "$IMPORT_RESPONSE" | jq .
IMPORT_ID=$(echo "$IMPORT_RESPONSE" | jq -r '.import.id')
echo -e "\n✅ Import created with ID: $IMPORT_ID\n"

# 4. Get Import Status (immediately - should be PENDING or PROCESSING)
echo "4️⃣ Getting Import Status (Initial - should be PENDING/PROCESSING)..."
curl -s http://localhost:8080/coupon-import-api/v1/imports/$IMPORT_ID | jq .
echo -e "\n"

# 5. Wait and check progress
echo "5️⃣ Waiting 1 second for processing..."
sleep 1
echo "Getting Import Status..."
curl -s http://localhost:8080/coupon-import-api/v1/imports/$IMPORT_ID | jq .
echo -e "\n"

# 6. Wait for completion
echo "6️⃣ Waiting for completion..."
sleep 2
echo "Getting Final Import Status..."
curl -s http://localhost:8080/coupon-import-api/v1/imports/$IMPORT_ID | jq .
echo -e "\n"

# 7. Test with file containing errors
echo "======================================"
echo -e "${YELLOW}7️⃣ Testing CSV Import with Validation Errors${NC}"
echo "Uploading sample_with_errors.csv (contains invalid records)..."
ERROR_IMPORT_RESPONSE=$(curl -s -X POST \
  http://localhost:8080/coupon-import-api/v1/imports \
  -H "Content-Type: multipart/form-data" \
  -F "file=@sample_with_errors.csv")

echo "$ERROR_IMPORT_RESPONSE" | jq .
ERROR_IMPORT_ID=$(echo "$ERROR_IMPORT_RESPONSE" | jq -r '.import.id')
echo -e "\n✅ Import created with ID: $ERROR_IMPORT_ID\n"

# 8. Wait for processing
echo "8️⃣ Waiting for processing to complete..."
sleep 3

# 9. Check status WITHOUT failed records details
echo "9️⃣ Getting Import Status (Summary only)..."
curl -s "http://localhost:8080/coupon-import-api/v1/imports/$ERROR_IMPORT_ID" | jq .
echo -e "\n"

# 10. Check status WITH failed records details
echo "🔟 Getting Import Status with Failed Records Details..."
curl -s "http://localhost:8080/coupon-import-api/v1/imports/$ERROR_IMPORT_ID?include_failures=true" | jq .
echo -e "\n"

echo "======================================"
echo "✅ All tests completed!"
echo ""
echo "📝 API Endpoints:"
echo "   - Health Check:  GET  http://localhost:8080/health"
echo "   - Hello:         GET  http://localhost:8080/coupon-import-api/v1/hello"
echo "   - Create Import: POST http://localhost:8080/coupon-import-api/v1/imports"
echo "   - Get Import:    GET  http://localhost:8080/coupon-import-api/v1/imports/{id}"
echo "   - With Failures: GET  http://localhost:8080/coupon-import-api/v1/imports/{id}?include_failures=true"
echo ""
echo "📊 Test Results:"
echo "   - Valid Import ID:   $IMPORT_ID"
echo "   - Error Import ID:   $ERROR_IMPORT_ID"
echo ""
echo "💡 Try these commands:"
echo "   curl http://localhost:8080/coupon-import-api/v1/imports/$IMPORT_ID | jq ."
echo "   curl http://localhost:8080/coupon-import-api/v1/imports/$ERROR_IMPORT_ID?include_failures=true | jq ."

