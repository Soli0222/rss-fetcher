# 開発ガイド

RSS フィードを取得し、検出した更新を Webhook に送る Go アプリケーションです。

## 検証

リポジトリルートで実行します。Go のバージョンは `go.mod`、golangci-lint のバージョンは `.github/workflows/test.yaml` を参照してください。

```sh
go mod tidy -diff
golangci-lint run
go test -race -count=1 ./...
go build ./...
```

ローカル QA では `httptest` とインメモリストアを使用します。実フィード、Webhook、Valkey は不要です。 手順は [README](README.md#外部認証なしのローカル-qa) を参照してください。
