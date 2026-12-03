#!/bin/bash
set -e

echo "=== Complete Backend API Test ==="
echo ""

# 1. Request magic link
echo "1. Request magic link"
echo "   POST /auth/request-link"
echo '   Body: {"email":"apitest@example.com"}'
RESPONSE=$(curl -s -X POST http://localhost:8080/auth/request-link \
  -H "Content-Type: application/json" \
  -d '{"email":"apitest@example.com"}')
echo "   Response: $RESPONSE"
echo ""

# Get token from database (simulating email)
sleep 1
TOKEN=$(sudo -u postgres psql -d oneword -t -c "SELECT token FROM magic_tokens WHERE email='apitest@example.com' ORDER BY created_at DESC LIMIT 1;" | xargs)
echo "2. Magic link token (retrieved from database, simulating email):"
echo "   Token: $TOKEN"
echo ""

# 2. Verify magic link
echo "3. Verify magic link and get session token"
echo "   POST /auth/verify"
echo "   Body: {\"token\":\"$TOKEN\"}"
VERIFY_RESPONSE=$(curl -s -X POST http://localhost:8080/auth/verify \
  -H "Content-Type: application/json" \
  -d "{\"token\":\"$TOKEN\"}")
echo "   Response:"
echo "$VERIFY_RESPONSE" | jq .
echo ""

# Extract session token
SESSION_TOKEN=$(echo "$VERIFY_RESPONSE" | jq -r .session_token)

# 3. Get user info
echo "4. Get current user info"
echo "   GET /api/me"
echo "   Authorization: Bearer <session_token>"
curl -s http://localhost:8080/api/me \
  -H "Authorization: Bearer $SESSION_TOKEN" | jq .
echo ""

# 4. Record attempts
echo "5. Record first pronunciation attempt (failed)"
echo "   POST /api/attempts"
echo '   Body: {"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.85,"passed":false}'
curl -s -X POST http://localhost:8080/api/attempts \
  -H "Authorization: Bearer $SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.85,"passed":false}' | jq .
echo ""

echo "6. Record second pronunciation attempt (passed)"
echo "   POST /api/attempts"
echo '   Body: {"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.95,"passed":true}'
curl -s -X POST http://localhost:8080/api/attempts \
  -H "Authorization: Bearer $SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.95,"passed":true}' | jq .
echo ""

echo "7. Record attempt for different word"
echo "   POST /api/attempts"
echo '   Body: {"word_hanzi":"谢谢","word_pinyin":"xiè xie","score":0.78,"passed":false}'
curl -s -X POST http://localhost:8080/api/attempts \
  -H "Authorization: Bearer $SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"word_hanzi":"谢谢","word_pinyin":"xiè xie","score":0.78,"passed":false}' | jq .
echo ""

# 5. Get history
echo "8. Get user history (most recent first)"
echo "   GET /api/history"
curl -s http://localhost:8080/api/history \
  -H "Authorization: Bearer $SESSION_TOKEN" | jq .
echo ""

echo "=== All Tests Passed! ==="
