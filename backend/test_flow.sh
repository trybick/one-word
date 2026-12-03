#!/bin/bash
set -e

echo "=== Testing One-Word Backend API ==="
echo ""

# 1. Request magic link
echo "1. Requesting magic link for test@example.com..."
curl -s -X POST http://localhost:8080/auth/request-link \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com"}' | jq .
echo ""

# Wait a moment and capture the token from server logs
sleep 1
echo "2. Check server logs for magic link token..."
echo "(In production, this would be sent via email)"
echo ""

# For the demo, we'll extract the token from the tmux session
# In a real scenario, the user would click the link in their email
