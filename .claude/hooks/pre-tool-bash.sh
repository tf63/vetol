#!/usr/bin/env bash

set -euo pipefail

# @NOTE: Deny commands that touch blocked paths or violate the vetol policy

INPUT=$(cat)
COMMAND=$(echo "$INPUT" | jq -r '.tool_input.command // empty')

DENIED_FILES=(
  ".env"
  "node_modules"
)

for denied_file in "${DENIED_FILES[@]}"; do
  if echo "$COMMAND" | grep -Fq -- "$denied_file"; then
    jq -n --arg cmd "$COMMAND" --arg pattern "$denied_file" '{
      hookSpecificOutput: {
        hookEventName: "PreToolUse",
        permissionDecision: "deny",
        permissionDecisionReason: ("アクセスが禁止されたパスです: " + $pattern + "。実行しようとしたコマンド: " + $cmd)
      }
    }'
    exit 2
  fi
done

CONFIG_FILE=".claude/vetol.json"

if [ ! -f "$CONFIG_FILE" ]; then
  jq -n --arg cfg "$CONFIG_FILE" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: ("vetol がセットアップされていません。ユーザーに確認してください: " + $cfg)
    }
  }'
  exit 2
fi

if DETAIL=$(vetol --config "$CONFIG_FILE" "$COMMAND" 2>&1 >/dev/null); then
  exit 0
fi

REASON="コマンドを実行できません: ${COMMAND}
${DETAIL}
実行できないことをユーザーに通知してください。"

jq -n --arg reason "$REASON" '{
  hookSpecificOutput: {
    hookEventName: "PreToolUse",
    permissionDecision: "deny",
    permissionDecisionReason: $reason
  }
}'

echo "$REASON" >&2
exit 2
