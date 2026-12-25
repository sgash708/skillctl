# skillctl

[English](README.md)

> **ステータス**: best-effort。`claude`・`codex` CLIの出力をパースしているため、どちらかの更新で動かなくなることがある。issueは歓迎するが、対応は遅れる場合がある。

GitHub上のskillリポジトリを **Claude Code** / **Codex** へplugin としてimportするCLI。skillリポジトリ側で必要な`marketplace.json`・`plugin.json`を生成する機能も持つ。

- `skillctl import`: skillリポジトリのskillを、Claude Code・Codex・その両方へimportする。対話ピッカーと引数指定のどちらでも使える
- `skillctl generate`: `SKILL.md`から`.claude-plugin/marketplace.json`、各skillの`plugin.json`、必要ならCodex用の`agents/openai.yaml`を生成する。`--check`は生成物が古いと失敗するのでCIに向く

## デモ

非対話モード(`--yes`)でimportし、Claude Codeで確認するまで。

![skillctl import(非対話モード)](docs/import-demo.gif)

対話モード。一覧からskillを選び、import先を選ぶ。

![skillctl import(対話モード)](docs/interactive-demo.gif)

## インストール

macOS・Linuxでは、次で最新版が`~/.local/bin`に入る。

```bash
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
mkdir -p ~/.local/bin
curl -fsSL "https://github.com/sgash708/skillctl/releases/latest/download/skillctl_${os}_${arch}.tar.gz" | tar -xz -C ~/.local/bin skillctl
```

`skillctl`が見つからないと言われたら、`~/.local/bin`をPATHに追加する。skillctlの更新は同じコマンドをもう一度実行する。削除は`~/.local/bin/skillctl`を消す。

[Releases](https://github.com/sgash708/skillctl/releases)から、OS/archに合ったアーカイブ(`skillctl_<os>_<arch>.tar.gz`、Windowsは`.zip`)を自分でダウンロードして展開し、`skillctl`をPATHの通った場所に置いてもよい。バイナリはAppleの公証を受けていないため、ブラウザでダウンロードしたものはmacOSに止められることがある。そのときは`xattr -d com.apple.quarantine <skillctlのパス>`で許可する。Goがあれば次でも入る。

```bash
go install github.com/sgash708/skillctl/cmd/skillctl@latest
```

`skillctl --version`で確認できる。Windows向けバイナリはビルドしているが、継続的なテストはしていない。

## import

```bash
# 対話モード: 一覧からskillを選び、import先も選ぶ
skillctl import --repo owner/skills

# 非対話モード
skillctl import <skill>... --repo owner/skills --target claude|codex|both --yes
```

| フラグ | 説明 |
| --- | --- |
| `--repo` | skillを管理しているGitHubリポジトリ(`owner/name`)。環境変数`SKILLCTL_REPO`でも指定できる |
| `--target` | `claude`・`codex`・`both`(デフォルト) |
| `--marketplace` | marketplace名。`generate --name`と揃える。省略時はリポジトリ名 |
| `--source` | marketplaceのsource。省略時は`https://github.com/<repo>`。ローカルディレクトリのパスも指定でき、skillリポジトリの開発中に使える |
| `-y`, `--yes` | 非対話モード。skill名が最低1つ必要 |

必要なもの: `--target`に応じた`claude`または`codex`のCLI(PATH上)。対話モードは[GitHub CLI](https://cli.github.com/)(`gh`)も使う。公開リポジトリでも`gh auth login`でのログインが要る。`gh`がなければ、skill名を引数で指定する。

importした後は、Claude Code・Codexのセッションを新しく始める。実行中のセッションには新しいskillが出てこない。

プロキシ環境などで`https://github.com/...`に繋がらないときは、SSHのURLを渡すと通ることがある。

```bash
skillctl import <skill> --repo owner/skills --yes --source git@github.com:owner/skills.git
```

> **セキュリティ**: skillはエージェント内で動くpluginで、hook・スクリプト・MCPサーバを含められる。信頼できるリポジトリからだけimportし、入れる前に中身を読むこと。

### skillの更新と削除

`skillctl import`は、インストール済みのskillを更新しない。更新や削除は、入れた先のCLIで行う。`<marketplace>`は、`--marketplace`を指定していなければリポジトリ名。

| | Claude Code | Codex |
| --- | --- | --- |
| 一覧 | `claude plugin list` | `codex plugin list` |
| 更新 | `claude plugin marketplace update <marketplace>`<br>`claude plugin update <skill>@<marketplace>` | `codex plugin marketplace upgrade <marketplace>` |
| 削除 | `claude plugin uninstall <skill>@<marketplace>` | `codex plugin remove <skill>@<marketplace>` |

`claude plugin update`がいつまでも`0.0.0`を最新と言うときは、そのリポジトリのmanifestがskillctl 0.1.1以前で生成されている。リポジトリの管理者が、新しいskillctlで`skillctl generate`を実行してpushする必要がある。

## manifestの生成

skillリポジトリのルートで実行する。

```bash
skillctl generate --owner <owner> --name <marketplace名> [<root>]
```

`--owner`は必須で、marketplaceの持ち主として表示される名前(GitHubのユーザー名など)を書く。`--name`を省略するとルートのディレクトリ名になる。`skillctl import`はGitHubのリポジトリ名を想定するので、同じ名前にする。違う名前にすると、使う人が`--marketplace <marketplace名>`を付ける必要がある。

生成されたファイルをコミットしてGitHubにpushすると、他の人が`skillctl import --repo <owner>/<リポジトリ名>`を使えるようになる。skillの追加・改名・削除や、frontmatterの変更をしたら、もう一度`generate`を実行してコミット・pushする。push前に試すには、ローカルのディレクトリからimportする。

```bash
skillctl import <skill> --repo <owner>/<リポジトリ名> --source "$PWD" --target claude --yes
```

marketplaceは、最初にimportしたときのsourceで登録されたままになる。ローカルで試した後にGitHubからimportするときは、先に`claude plugin marketplace remove <marketplace名>`を実行する。

想定する構成: ルート直下のサブディレクトリのうち、`SKILL.md`を持つものが1つのskill。`.`で始まるディレクトリは無視する。

```text
my-skills/
├── .claude-plugin/marketplace.json   # 生成される
├── code-review/
│   ├── SKILL.md
│   └── .claude-plugin/plugin.json    # 生成される
└── release-notes/
    ├── SKILL.md
    ├── scripts/                      # 他のファイルは自由に置ける
    └── agents/openai.yaml            # 条件を満たすときだけ生成される(下記)
```

`SKILL.md`のfrontmatterに`name`と`description`が要る。

```markdown
---
name: code-review
description: Review a diff for correctness bugs
---
```

Codex用の`agents/openai.yaml`は、frontmatterに`disable-model-invocation: true`か`codex:`セクションを書くと生成される。`codex:`には`display_name`・`short_description`・`icon_small`・`icon_large`・`brand_color`・`default_prompt`・`dependencies.tools`を書ける([Codex skills docs](https://developers.openai.com/codex/skills))。`icon_small`/`icon_large`はskillディレクトリからの相対パス(`./assets/icon.png`など)。

オプション:

- `--check`: 書き込まず、生成物が古ければ非0で終了する。CIで使う。手元とCIでskillctlの版を揃える。版が違うと生成物も違うことがあり、`--check`は古いと判定する。0.1.1以前から新しい版に上げたときがこれにあたる。新しい版で`skillctl generate`を一度実行し、結果をpushする
- `--strict`: skillディレクトリに`SKILL.md`・`README.md`・`.claude-plugin/`・`agents/`・`assets/`(画像のみ、サブディレクトリ不可)以外があるとエラーにする。hookやMCP定義、スクリプトをリポジトリに入れたくないときに使う

## 開発

```bash
go test ./... -coverprofile=coverage.out
```

## ライセンス

[MIT](LICENSE)
