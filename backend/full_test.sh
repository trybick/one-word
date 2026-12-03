#!/bin/bash
set -e

echo "=== Full Backend API Test Flow ==="
echo ""

# 1. Request magic link
echo "1. Request magic link"
echo "   POST /auth/request-link"
RESPONSE=$(curl -s -X POST http://localhost:8080/auth/request-link \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@example.com"}')
echo "   Response: $RESPONSE"
echo ""

# Extract token from logs (simulating email)
sleep 1
TOKEN=$(tmux -f /exec-daemon/tmux.portal.conf capture-pane -t backend-server -p | grep "token=" | tail -1 | sed 's/.*token=//' | tr -d '\n')
echo "2. Magic link received (from server logs):"
echo "   Token: ${TOKEN:0:40}..."
echo ""

# 2. Verify magic link
echo "3. Verify magic link"
echo "   POST /auth/verify"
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
curl -s http://localhost:8080/api/me \
  -H "Authorization: Bearer $SESSION_TOKEN" | jq .
echo ""

# 4. Record an attempt
echo "5. Record first pronunciation attempt"
echo "   POST /api/attempts"
curl -s -X POST http://localhost:8080/api/attempts \
  -H "Authorization: Bearer $SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.85,"passed":false}' | jq .
echo ""

# 5. Record another attempt (passed this time)
echo "6. Record second pronunciation attempt (passed)"
echo "   POST /api/attempts"
curl -s -X POST http://localhost:8080/api/attempts \
  -H "Authorization: Bearer $SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"word_hanzi":"你好","word_pinyin":"nǐ hǎo","score":0.95,"passed":true}' | jq .
echo ""

# 6. Get history
echo "7. Get user history"
echo "   GET /api/history"
curl -s http://localhost:8080/api/history \
  -H "Authorization: Bearer $SESSION_TOKEN" | jq .
echo ""

echo "=== Test Complete ==="
