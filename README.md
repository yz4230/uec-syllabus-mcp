# UEC Syllabus MCP Server

電気通信大学の2026年度シラバスを検索・取得する、読み取り専用のMCPサーバです。

対象は次の2課程です。

- `31`: 情報理工学域
- `33`: 情報理工学研究科（博士前期課程）

## Tools

### `list_catalogs`

利用可能な課程、科目数、学期区分を返します。

```json
{"year": 2026}
```

### `search_courses`

科目名、担当教員、時間割コード、課程、学期、曜日、時限で科目を検索します。一覧HTMLだけを使用するため、検索時に各科目の詳細ページは取得しません。

```json
{
  "year": 2026,
  "catalog_ids": ["31", "33"],
  "query": "機械学習",
  "terms": ["前学期"],
  "days": ["mon"],
  "periods": [1],
  "limit": 20
}
```

結果の `course_id` を `get_syllabus` に渡します。結果が多い場合は、返された `next_cursor` を次の呼び出しの `cursor` に指定してください。

### `get_syllabus`

科目の詳細シラバスを取得します。

```json
{"course_id": "2026:33:25131106"}
```

## Run

要件はGo 1.26以降です。

標準ではStreamable HTTPサーバとして、ポート8080で起動します。

```bash
go run . serve
```

ポートはフラグまたは `PORT` 環境変数で変更できます。

```bash
go run . serve --port 18080
PORT=18080 go run . serve
```

stdioを使う場合だけ、明示的に指定します。

```bash
go run . serve --stdin
```

## OAuth

HTTP モードでは、`MCP_PASSWORD` と `MCP_PUBLIC_URL` を両方設定すると [mcpauth](https://github.com/yz4230/mcpauth) による OAuth で `/mcp` を保護します。ChatGPT や Claude のコネクタから接続すると、パスワード入力ページが表示されます。どちらも未設定なら認証なしで動作し、片方だけの場合は起動に失敗します。

| 変数 | 既定値 | 説明 |
|---|---|---|
| `MCP_PASSWORD` | なし | ログインページのパスワード |
| `MCP_PUBLIC_URL` | なし | クライアントから見た公開 URL(例: `https://mcp.example.com`) |
| `MCP_STATE_FILE` | `oauth_state.json`(Docker では `/data/oauth_state.json`) | 登録済みクライアントとトークンの保存先 |
| `MCP_REDIRECT_URIS` | なし | ChatGPT と Claude に加えて許可するリダイレクト URI(カンマ区切り) |

`docker:run` は `<CONTAINER_NAME>-data` ボリュームを `/data` にマウントするので、コンテナを作り直してもトークンは保持されます。

## Docker

Dockerイメージのビルドとコンテナ操作にはmiseタスクを利用できます。

```bash
mise run docker:build
mise run docker:run
mise run docker:stop
mise run docker:rm
```

デフォルトのイメージ名とコンテナ名は `uec-syllabus-mcp`、公開ポートは `8080` です。`IMAGE_NAME`、`CONTAINER_NAME`、`HOST_PORT`、`CONTAINER_PORT` で上書きできます。`.env` が存在する場合、`docker:run` が自動的に読み込みます。

## Configuration

| 環境変数 | デフォルト | 説明 |
|---|---:|---|
| `PORT` | `8080` | HTTP待受ポート |
| `UEC_SYLLABUS_CACHE_MINUTES` | `60` | 一覧・詳細キャッシュの有効時間 |
| `UEC_SYLLABUS_TIMEOUT_SECONDS` | `20` | 上流HTTPリクエストのタイムアウト |
| `UEC_SYLLABUS_BASE_URL` | 電通大公開シラバスURL | テスト・ミラー用のベースURL |

## Tests

```bash
go test ./...
```

通常のテストはローカルのHTMLフィクスチャとテストHTTPサーバを使用します。公開シラバスに接続するライブテストは明示的に実行します。

```bash
UEC_SYLLABUS_LIVE_TEST=1 go test ./pkg/syllabus -run TestLiveUECSyllabus
```

## Data handling

- 一覧ページをキャッシュし、検索はローカルで行います。
- 詳細ページは `get_syllabus` の呼び出し時に遅延取得します。
- HTML内の全角・半角表記は検索時にNFKC正規化します。
- 応答には元ページのURLと取得時刻を含めます。
- キャッシュ更新時に上流取得が失敗した場合、詳細データは `stale: true` として既存キャッシュを返します。
