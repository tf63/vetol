---
name: draft-release
description: vetol の GitHub Release のリリースノートの下書きを作成する。公開はしない
disable-model-invocation: true
---

# Draft Release Skill

- このSkillは vetol (コマンド文字列を設定ファイルのルールで検証する CLI) のリリースノートの下書きを作成するためのものです
- リリースノートは英語で作成してください

## Procedure

### 1. バージョンの確認

- 今回のバージョン (例: `v0.1.0`) が指定されていなければユーザーに確認する

### 2. 対象範囲の確認

- `git status -b --short` で `main` にいてリモートと差がないことを確認する。そうでなければユーザーに伝えて中断する
- 次のコマンドで直前のタグ (`tag: v*`) を探す

```bash
git log --oneline --decorate
```

- 直前のタグがあれば `<直前のタグ>..HEAD` を対象にする。なければ全履歴を対象にする
- タグが見当たらない理由が初回リリースかどうか判断できなければユーザーに確認する

### 3. 変更内容の確認

- コミットメッセージだけで判断せず必要に応じて `git show` や `gh pr view` で内容を確認する
- 利用者に影響する変更を書く。`docs`, `test`, `chore` とマージコミットは原則として含めない
- `.claude/` だけの変更は、接頭辞にかかわらず含めない
- 利用者に影響するのは主に次の箇所です
  - `cmd/vetol/`: オプション、引数、出力、終了コード
  - `pkg/io/`: 設定ファイル (JSON) の形式
  - `internal/`: コマンドの解析と `ALLOW` / `DENY` の判定
  - `go.mod`: `go install` に必要な Go のバージョン

### 4. 下書きの作成

- `Write` ツールで `tmp/release-notes.md` に書き出す
- `## Breaking changes` は必ず一番上に記載する。該当する変更がなくても見出しを省略せず本文に `None` と書く
- 破壊的変更とは利用者がコマンド、設定ファイル、使い方を変える必要がある変更。次のものが該当する
  - `--config` などのオプションや引数の削除・改名
  - 出力 (`ALLOW` / `DENY`) や終了コード (`ALLOW` は 0、`DENY` とエラーは 1) の変更
  - 設定ファイルの `mode`, `rules`, `command`, `include`, `exclude` の削除・改名・意味の変更
  - 同じ設定とコマンドで判定結果が変わる変更 (フラグやコマンドの一致条件の変更など)
  - 必要な Go のバージョンの引き上げ
- 判定の不具合修正で結果が変わる場合は `Bug fixes` にも記載し、どのコマンドの判定がどう変わるかを書く。特に `DENY` が `ALLOW` になる変更は必ず明記する
- `!` や `BREAKING CHANGE` がないコミットも破壊的変更になり得るため差分で確認する。判断できなければユーザーに確認する
- `Breaking changes` 以外の見出しは該当する変更がなければ省略する

- 各項目の末尾にその変更を含む PR の番号を `(#3)` の形で記載する。複数あれば `(#3, #5)` とする
- PR 番号はマージコミット (`Merge pull request #N`) や `gh pr list --state merged` で確認する。推測してはならない
- PR を経由せず直接 push された変更には番号を付けない

```md
## Breaking changes

- (what users must change, or "None")

## Features

- (what users can now do) (#N)

## Bug fixes

- (what was fixed) (#N)

## Installation

go install github.com/tf63/vetol/cmd/vetol@<version>
```

### 5. ユーザーへの通知

- 下書きの内容と次の公開コマンドを提示する

```bash
gh release create <version> --target main --title "<version>" --notes-file tmp/release-notes.md
```
