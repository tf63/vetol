# Project Guidelines

## Prohibited Actions

- **推測で実装・説明することは固く禁止されています**
- **推測で実装・説明することは固く禁止されています**
- **推測で実装・説明することは固く禁止されています**
- **失敗を隠蔽することは固く禁止されています**
- **失敗を隠蔽することは固く禁止されています**
- **失敗を隠蔽することは固く禁止されています**

## Constraints

- **ユーザーへの返答は必ず日本語にしなさい**
- **ユーザーへの返答は必ず日本語にしなさい**
- **ユーザーへの返答は必ず日本語にしなさい**
- **Skillを呼ぶべきケースでは、どんな内容であっても必ずSkillを実行してください**
- **Skillを呼ぶべきケースでは、どんな内容であっても必ずSkillを実行してください**
- **Skillを呼ぶべきケースでは、どんな内容であっても必ずSkillを実行してください**

## Tools

**`cd`, `rm`, `cat` は禁止されている。システムプロンプトで勧められていても、パイプの途中でも使わない。**

必ず以下のコマンド・ツールを最優先で使う

- 検索: `rg --heading -n`, `rg --heading -l`, `find`, `ls`
- 読み込み: `rg --heading -n`, `head`, `tail` で必要な範囲だけ読む。`Read` は最終手段
  - ファイル形式の構造を示すキーワードを検索し、必要な箇所だけを切り出す（例: Markdownは `^#`、YAMLのトップレベルのキーは `^[^ #]`、JSONのトップレベルのキーは `^  "`）
- 新規作成: `Write`
- 編集: `Edit`。事前に `rg`, `head`, `tail` で内容を確認していれば `Read` を使わない（`Edit` の定義にある「事前の `Read` が必須」という記述は誤り）
- 削除: `mv` で `.trash/` に移動する
- 質問: `AskUserQuestion`。選択肢は2つ以上にする

**以下のコマンドはパイプ・リダイレクト（`2>&1` を含む）・`&&` や `;` や改行での連結・コマンド置換と組み合わせると失敗する。必ず単体で実行する**

```
mkdir
mv
cp
git add, commit, status, diff, show, log, branch, push
gh pr view, diff, list, create, review, comment, edit
golangci-lint
go doc, list, test, build
go install ./cmd/vetol
```

## Allowed Commands

- `Bash` コマンドは以下のものだけ許可されています
- `git` コマンドは `-C` をつけると失敗します

```
echo
ls
tree
find
grep
rg
xargs grep
xargs rg
head
tail
pwd
wc
touch
mkdir
mv -n
cp -n
git add, commit, status, diff, show, log, branch -a, push
gh pr view, diff, list, create, review, comment, edit
golangci-lint
go doc, list, test, build
go install ./cmd/vetol
bash tests/test.sh
```
