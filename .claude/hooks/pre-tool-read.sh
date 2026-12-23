#!/usr/bin/env bash

set -euo pipefail

# @NOTE: Deny reads of blocked paths and allow_large

INPUT="$(cat)"
FILE_PATH=$(jq -r '.tool_input.file_path' <<<"$INPUT")
INSTRUCTION=$(
  cat <<EOF
代わりに offset と limit、または rg、head、tail を使ってください。

使い方:
- offset と limit: 狭い範囲を読む
- rg --heading -n: シンボルやクラスを探す
- sed -n START,ENDp: 狭い範囲を読む
- head -c: 先頭の N バイトを読む
- tail -c: 末尾の N バイトを読む

例:
  rg --heading -n 'def perform' $FILE_PATH
  sed -n '120,180p' $FILE_PATH
  head -c 5000 $FILE_PATH
  tail -c 5000 $FILE_PATH
EOF
)

deny() {
  local reason="$1"

  jq -n \
    --arg reason "$reason" \
    '{
      hookSpecificOutput: {
        hookEventName: "PreToolUse",
        permissionDecision: "deny",
        permissionDecisionReason: $reason
      }
    }'

  exit 2
}

if jq -e '.tool_input.allow_large == true' <<<"$INPUT" >/dev/null; then
  deny "allow_large は禁止されています。${INSTRUCTION}"
fi

case "$FILE_PATH" in
node_modules/* | */node_modules/* | \
  deprecated/* | */deprecated/*)
  deny "読み込みが禁止されたパスです: $FILE_PATH"
  ;;
esac
