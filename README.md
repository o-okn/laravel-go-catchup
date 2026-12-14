# laravel-go-catchup

2026 年 12 月に beta で出た [Laravel Go](https://laravel.com/go) を触ってキャッチアップするためのリポジトリ。

同じアプリ（チームのタスク管理）を **Laravel Go** と **Laravel（PHP）** の両方で作り、機能ごとに見比べられるようにしている。主役は Laravel Go。PHP 版は「本家の Laravel ならこう書く」という参照用。

- Go は書き慣れているが、PHP / Laravel はあまり書いたことがない人が読む前提
- どちらもそれぞれの標準の書き方（公式スターターキットと公式ドキュメントのやり方）に従う。片方に寄せて書かない

## 構成

```
go/     Laravel Go のアプリ（laravel new --go の雛形から）
php/    Laravel 13 のアプリ（React スターターキット + Sail）
docs/   機能ごとの見比べノート（PHP ではこう、Go ではこう、違いとその理由）。入口は docs/README.md
```

## 題材: チームのタスク管理

| 機能 | 主に学ぶこと | docs |
| --- | --- | --- |
| （雛形） | ディレクトリの対応、リクエストの流れ | [00](docs/00-overview.md) |
| データモデル | マイグレーション、モデル、リレーション（多対多・中間テーブル）、enum、ソフトデリート、ファクトリー | [01](docs/01-models.md) |
| ユーザー登録・ログイン | 認証、セッション、ミドルウェア | [02](docs/02-auth.md) |
| プロジェクトとメンバー | resource ルート、バリデーション、Policy による認可 | [03](docs/03-crud-and-policy.md) |
| タスク（担当者・期限・ステータス） | 入れ子のルート、ルートモデルバインディング、絞り込み、ページネーション、部分更新 | [04](docs/04-tasks.md) |
| コメントとタグ | Eager Loading と N+1、多対多 | [05](docs/05-relations-and-n-plus-1.md) |
| 担当者への通知 | イベントとリスナー、キュー、メール | [06](docs/06-events-queues-mail.md) |
| 期限が近いタスクのリマインド | スケジューラ、コンソールコマンド | [07](docs/07-scheduler-and-commands.md) |
| 添付ファイル | ストレージ、アップロードのバリデーション | [08](docs/08-storage.md) |
| JSON API | API Resource、トークン認証 | [09](docs/09-json-api.md) |
| リアルタイム更新 | ブロードキャスト（Reverb） | [10](docs/10-broadcasting.md) |
| 週次レポート | Laravel Go の Workflow と、PHP のジョブチェーン・バッチの比較 | [11](docs/11-workflows-vs-batches.md) |

上の機能はすべて両方に実装してある。進め方は GitHub の issue を参照。

## 読み方

1. [docs/README.md](docs/README.md)（目次と読む順番）から、章を順に読む。各章から両方のコードへリンクしている
2. 章をまたいだ設計の違いは [docs/differences.md](docs/differences.md)、書くときの引き表は [docs/cheatsheet.md](docs/cheatsheet.md)（PHP ↔ Go のディレクトリ・コマンド・API）
3. 気になったところは `go/` と `php/` の同じ機能のファイルを並べて読む
4. テストを読むと、その機能が何をするかが一番早く分かる

## 動かし方

必要なもの: Docker、Go 1.27 以上、Node.js 24（または 22.18 以上）、[Laravel CLI](https://laravel.com/go/docs/installation)（無くても `go run .` で代わりになる）。PHP は Mac に入っているものを使わず、すべて Docker（Sail）の中で動かす。

| アプリ | URL | DB（ホスト側のポート） | Redis | その他 |
| --- | --- | --- | --- | --- |
| Go（`go/`） | http://127.0.0.1:8000 | 5433 | 6380 | Reverb 8090 |
| PHP（`php/`） | http://localhost:8080 | 5432 | 6379 | Reverb 8091、Mailpit http://localhost:8025、Vite 5173 |

> 8000 番を別のアプリが使っているときは、`go/.env` に `SERVER_PORT=8010` のように書けば Go のアプリはそのポートで起動する（`.env` はコミットしない）。

### Go（Laravel Go）

```sh
cd go
cp .env.example .env
go run . key:generate          # APP_KEY を .env に書く
docker compose up -d --wait    # postgres（5433）と redis（6380）
go run . migrate               # laravel CLI があれば `laravel migrate` でもよい
npm install
laravel dev                    # サーバー・キューワーカー・Vite をまとめて起動（`npm run dev` でも同じ）
laravel reverb:start           # 別のターミナルで。リアルタイム更新の WebSocket サーバー（8090）
```

http://127.0.0.1:8000 を開く。止めるときは `laravel dev` を Ctrl+C、DB は `docker compose down`（データは volume に残る。消すなら `docker compose down -v`）。

テストとチェック（`docker compose up -d --wait` で DB を起動しておく。テストは `laravel_test_1` などのコピーを自動で作るので、開発用の DB は汚れない）:

```sh
cd go
go test ./...
go vet ./...
gofmt -l .                     # 何も出なければ OK
npm run types:check
npm run check                  # フロントの lint / format
```

Laravel Go のドキュメントは `go.laravel.com` に同梱されている。場所は `cd go && .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` で分かる（例: `~/go/pkg/mod/go.laravel.com@v0.2.0/docs`）。

### PHP（Laravel 13 + Sail）

初回だけ、Sail がまだ無いので Composer の Docker イメージで依存を入れる。

```sh
cd php
cp .env.example .env
docker run --rm -u "$(id -u):$(id -g)" -v "$(pwd)":/var/www/html -w /var/www/html \
  -e COMPOSER_HOME=/tmp/composer laravelsail/php84-composer:latest composer install
./vendor/bin/sail up -d                 # 初回はイメージのビルドで数分かかる
./vendor/bin/sail artisan key:generate
./vendor/bin/sail artisan migrate
./vendor/bin/sail npm install
./vendor/bin/sail npm run build         # 開発中は `./vendor/bin/sail npm run dev`
./vendor/bin/sail artisan queue:work    # 通知メールやリアルタイム更新はキューを通る
```

Reverb（リアルタイム更新の WebSocket サーバー）は `compose.yaml` の `reverb` サービスとして `sail up` で一緒に起動する。

http://localhost:8080 を開く。止めるときは `./vendor/bin/sail down`（データは volume に残る。消すなら `./vendor/bin/sail down -v`）。

テストとチェック:

```sh
cd php
./vendor/bin/sail artisan test           # Pest
./vendor/bin/sail bin pint --test        # コードスタイル（直すなら --test を外す）
./vendor/bin/sail composer types:check   # Larastan（PHPStan、level 7）
./vendor/bin/sail npm run types:check
./vendor/bin/sail npm run check          # フロントの lint / format
```

`npm run build` の途中で `php artisan wayfinder:generate` が呼ばれるので、PHP 側の npm は Mac で直接ではなく `./vendor/bin/sail npm ...` で動かす。

### 両方を同時に動かすとき

ポートは上の表のとおりぶつからないようにしてある。ただし Sail は Vite 用に 5173 番を常に使うので、Go 側の `npm run dev:vite` は空いている次のポート（5174 など）で起動する。

### CI

`.github/workflows/ci.yml` が push（main）と pull request で動く。Go は gofmt・vet・`go test -race`・`types:check`、PHP は Pint と `artisan test`。どちらも Postgres のサービスコンテナを使う。
