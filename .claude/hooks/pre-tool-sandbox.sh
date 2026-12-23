#!/usr/bin/env bash

set -euo pipefail

# @NOTE: Deny sandbox-excluded commands combined with other shell syntax, which would run them inside the sandbox

jq '
  (.tool_input.command // "")
  | gsub("\\\\(.|\n)|\u0027[^\u0027]*\u0027|\"(\\\\(.|\n)|[^\"\\\\])*\""; "")
  | gsub("^\\s+|\\s+$"; "")
  | if test("(^|[|;&\n(`])\\s*(mkdir|cp|mv|golangci-lint|go\\s+(test|build|list|doc|install)|git\\s+(add|commit|status|diff|show|log|branch|push)|gh\\s+pr\\s+(view|diff|list|create|review|comment|edit))(\\s|[|<>;&)`]|$)")
      and test("[|<>;&\n`]|\\$\\(") then
      {
        hookSpecificOutput: {
          hookEventName: "PreToolUse",
          permissionDecision: "deny",
          permissionDecisionReason: "mkdir / cp / mv / golangci-lint / go (test, build, list, doc, install) / git (add, commit, status, diff, show, log, branch, push) / gh pr (view, diff, list, create, review, comment, edit) は必ず単体で実行してください。パイプ・リダイレクト（2>&1 を含む）・&& や ; や改行での連結・コマンド置換と組み合わせると、サンドボックス内で実行されて失敗します。コマンドを1つずつ分けて実行してください。"
        }
      }
    else
      empty
    end
'
