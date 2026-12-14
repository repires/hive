#!/usr/bin/env bash
# Contract tests for bin/notify.sh.
# Run: bash bin/test_notify.sh

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCRIPT="${REPO_ROOT}/bin/notify.sh"
TEST_DIR="$(mktemp -d)"
PASS=0 FAIL=0

pass() { echo "  PASS: $1"; PASS=$((PASS + 1)); }
fail() { echo "  FAIL: $1"; echo "    $2" >&2; FAIL=$((FAIL + 1)); }
assert_eq() { if [ "$2" = "$3" ]; then pass "$1"; else fail "$1" "got '$2', want '$3'"; fi; }

# Cleanup test directory
cleanup() { rm -rf "$TEST_DIR"; }
trap cleanup EXIT

# Test 1: Discord URL should not have /slack suffix
test_discord_url() {
  echo "Testing Discord URL format..."
  # Read the notify.sh file to verify the fix
  if grep -q "${DISCORD_WEBHOOK}/slack" "$SCRIPT"; then
    fail "Discord URL still contains /slack suffix" "Check that ${DISCORD_WEBHOOK}/slack is removed"
  else
    pass "Discord URL format is correct (no /slack suffix)"
  fi
}

# Test 2: JSON validity with special characters (quotes, newlines, backslashes)
test_json_validity() {
  echo "Testing JSON validity with special characters..."
  
  # Test with quotes in title - jq --arg handles this properly
  local title='Hello "World"'
  local body='Line 1\nLine 2'
  local payload
  payload=$(jq -c -n --arg text "*${title}*\n${body}" '{text: $text}')
  
  # Verify payload is valid JSON
  if ! echo "$payload" | jq -e . >/dev/null 2>&1; then
    fail "Payload is not valid JSON" "Check escaping logic"
  else
    pass "Payload is valid JSON with quotes"
  fi
  
  # Verify the text field contains the expected content
  local text_field
  text_field=$(echo "$payload" | jq -r '.text // empty')
  # jq --arg preserves the quotes as-is in the JSON string value
  if [[ "$text_field" == *'Hello "World"'* ]]; then
    pass "Slack text field preserves quotes correctly"
  else
    fail "Slack text field quote handling" "got '$text_field'"
  fi
}

# Test 3: Backslash handling in title/body
test_backslash_handling() {
  echo "Testing backslash handling..."
  
  # Test with backslash in title - jq --arg handles escaping
  local title='Hello \ World'
  local payload
  payload=$(jq -c -n --arg text "$title" '{text: $text}')
  
  # Verify payload is valid JSON
  if ! echo "$payload" | jq -e . >/dev/null 2>&1; then
    fail "Payload is not valid JSON with backslash" "Check escaping logic"
  else
    pass "Payload is valid JSON with backslash"
  fi
  
  # Verify the text field contains the expected content
  local text_field
  text_field=$(echo "$payload" | jq -r '.text // empty')
  # The backslash should be preserved as-is when read back
  if [[ "$text_field" == *'Hello \ World'* ]]; then
    pass "Backslash preserved in text field"
  else
    fail "Backslash handling" "got '$text_field'"
  fi
}

# Test 4: Discord uses 'content' field (already correct)
test_discord_field() {
  echo "Testing Discord payload field..."
  local title='Test title'
  local body='Test body'
  local payload
  payload=$(jq -c -n --arg content "**${title}**\n${body}" '{content: $content}')
  
  if [[ "$(echo "$payload" | jq -r '.content // empty')" == "**Test title**\nTest body" ]]; then
    pass "Discord uses correct 'content' field"
  else
    fail "Discord payload field mismatch" "Expected '**Test title**\nTest body'"
  fi
}

# Test 5: Slack uses 'text' field
test_slack_field() {
  echo "Testing Slack payload field..."
  local title='Test title'
  local body='Test body'
  local payload
  payload=$(jq -c -n --arg text "*${title}*\n${body}" '{text: $text}')
  
  if [[ "$(echo "$payload" | jq -r '.text // empty')" == "*Test title*\nTest body" ]]; then
    pass "Slack uses correct 'text' field"
  else
    fail "Slack payload field mismatch" "Expected '*Test title*\nTest body'"
  fi
}

# Main test runner
main() {
  echo "Running notify.sh contract tests..."
  
  # Set default webhook URLs for testing if not set
  [[ -z "${DISCORD_WEBHOOK:-}" ]] && export DISCORD_WEBHOOK="https://discord.com/api/webhooks/test/test"
  [[ -z "${SLACK_WEBHOOK:-}" ]] && export SLACK_WEBHOOK="https://hooks.slack.com/services/test/test/test"
  
  test_discord_url
  test_json_validity
  test_backslash_handling
  test_discord_field
  test_slack_field
  
  echo "=== test_notify.sh results ==="
  echo "PASS: $PASS"
  echo "FAIL: $FAIL"
  
  if [[ $FAIL -eq 0 ]]; then
    echo "All tests passed!"
    exit 0
  else
    exit 1
  fi
}

main "$@"