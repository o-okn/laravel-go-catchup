# laravel-go-catchup

Laravel Go（beta）をキャッチアップするためのリポジトリ。同じアプリを `go/`（Laravel Go）と `php/`（Laravel 13）で作り、`docs/` に見比べノートを書く。読む人は Go に慣れていて PHP / Laravel に不慣れ。

## 守ること

- **Laravel Go の API を推測しない。** `go/AGENTS.md` と `go/.agents/skills/` に従い、インストール済みの `go.laravel.com` に同梱されたドキュメントで確かめてから書く。Laravel PHP や他の Go フレームワークの書き方を持ち込まない
- **PHP 側は Laravel 公式の標準の書き方。** artisan の make コマンドで作れるものは make で作る（Form Request、Policy、Resource、Job、Notification など）。Laravel 13 / PHP 8.4 の書き方（型宣言、enum、readonly など）
- **片方に寄せない。** 同じ機能でも、それぞれの標準の書き方が違うならその違いを残し、docs に理由を書く
- 説明はコードコメントではなく `docs/` に書く。コードコメントは「なぜ」が自明でないところだけ（Laravel Go の AGENTS.md の方針と同じ）
- 機能を足すときは、Go・PHP・docs・両方のテストを同じ PR に入れる

## 依存について

- 雛形（`laravel new --go` と React スターターキット、Sail）が入れる依存と、issue 本文で名前を挙げた依存は入れてよい
- それ以外の依存を足すときは PR 本文の「判断したこと」に理由を書く

## 動かし方とテスト

- Go: `cd go && go test ./...`、`go vet ./...`、`gofmt -l .`、`npm run types:check`
- PHP: `cd php && ./vendor/bin/sail up -d` のあと `./vendor/bin/sail artisan test`、`./vendor/bin/sail bin pint --test`
- PHP は Mac のローカルの PHP（XAMPP の 8.2）を使わない。必ず Sail（Docker）経由で動かす

## docs の書き方

- `docs/NN-<topic>.md`。各章は「やりたいこと → Laravel（PHP）ではこう → Laravel Go ではこう → 違いと理由 → 読むファイル」の順
- コードは抜粋して載せ、元ファイルへ相対リンクを張る
- 日本語で書く
