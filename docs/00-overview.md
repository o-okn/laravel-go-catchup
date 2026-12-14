# 00. 全体像: 2 つの雛形の対応

## やりたいこと

同じ機能を `go/`（Laravel Go）と `php/`（Laravel 13）で書いて見比べる前に、「PHP のこのファイルは Go のどこに当たるか」と「リクエストがどこを通ってレスポンスになるか」をそろえておく。

どちらも雛形のまま。

- `go/`: `laravel new go --go`（Laravel CLI 0.5.1、`go.laravel.com` v0.2.0）
- `php/`: `laravel/react-starter-kit`（Laravel 13、Inertia + React、Fortify の認証つき）+ Sail（pgsql・redis・mailpit）+ Pest

## Laravel（PHP）ではこう

`public/index.php` が [`bootstrap/app.php`](../php/bootstrap/app.php) を読み、`Application::configure()` でルート・ミドルウェア・例外処理を組み立てる。

```php
return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        commands: __DIR__.'/../routes/console.php',
        health: '/up',
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->web(append: [
            HandleAppearance::class,
            HandleInertiaRequests::class,
            AddLinkHeadersForPreloadedAssets::class,
        ]);
    })
```

設定は `config/*.php` に、サービスの登録は `app/Providers/*ServiceProvider.php` にある。クラスはサービスコンテナが自動で解決して、コントローラのコンストラクタやメソッドの引数に注入する。`.env` は `config/*.php` から `env()` で読む。

ルートは [`routes/web.php`](../php/routes/web.php)。ページを返すだけなら `Route::inertia()` でコントローラなしに書ける。

```php
Route::inertia('/', 'welcome')->name('home');

Route::middleware(['auth', 'verified'])->group(function () {
    Route::inertia('dashboard', 'dashboard')->name('dashboard');
});
```

## Laravel Go ではこう

[`main.go`](../go/main.go) が `laravel.Run(bootstrap.Options())` を呼ぶだけ。アプリの組み立ては [`bootstrap/app.go`](../go/bootstrap/app.go) の `Options()` が返す `laravel.Options` 構造体に全部書く。

```go
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
		},
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Jobs:       jobs.All,
		Services:   laravel.BuildServices(services.New),
		// ...
	}
}
```

ルートは [`routes/web.go`](../go/routes/web.go)。ハンドラは `func(*web.Request) *web.Response` の普通の関数で、リソースごとのパッケージ（`handlers/welcome` など）に置く。

```go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
}
```

```go
// handlers/welcome/welcome.go
func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version})
}
```

設定ファイル（`config/*.php` に当たるもの）はなく、設定は `.env` の環境変数から直接読む。自前のサービスは [`services/services.go`](../go/services/services.go) の `Services` 構造体にフィールドとして持たせ、`services.From(ctx)` で取り出す。

## ディレクトリの対応表

| やること | Laravel（`php/`） | Laravel Go（`go/`） |
| --- | --- | --- |
| エントリポイント | `public/index.php`、`artisan` | `main.go`（サーバーもコマンドも同じバイナリ） |
| アプリの組み立て | `bootstrap/app.php` | `bootstrap/app.go` の `Options()` |
| 設定 | `config/*.php` + `.env` | `.env` のみ（必要なら `Options.Configure`） |
| Web のルート | `routes/web.php` | `routes/web.go` |
| API のルート | `routes/api.php`（雛形には無い。`artisan install:api` で作る） | `routes/api.go`（`/api` が前に付く） |
| ブロードキャストのチャンネル | `routes/channels.php`（`install:broadcasting` で作る） | `routes/channels.go` |
| コンソールコマンドとスケジュール | `app/Console/Commands/`、`routes/console.php` | `commands/`（`commands.All`、`commands.Schedule`） |
| コントローラ / ハンドラ | `app/Http/Controllers/` | `handlers/<resource>/` |
| ミドルウェア | `app/Http/Middleware/` | 機能ごとのパッケージ（`middleware` という名前のパッケージは作らない） |
| Form Request / バリデーション | `app/Http/Requests/` | ハンドラの中で `r.Validate` と型付きの構造体 |
| モデル | `app/Models/`（Eloquent） | `models/` |
| マイグレーション | `database/migrations/*.php` | `database/migrations/*.go`（`migrations.All` に並べる） |
| ファクトリ | `database/factories/` | `database/factories/` |
| シーダー | `database/seeders/` | `database/seeders/` |
| サービスコンテナ / サービスプロバイダ | `app/Providers/`、`app()`、コンストラクタ注入 | `services/services.go` の `Services` と `services.From(ctx)` |
| ジョブ | `app/Jobs/` | `jobs/`（`jobs.All` に並べる） |
| イベントとリスナー | `app/Events/`、`app/Listeners/`（自動検出） | `events/`、`listeners/`（`listeners.All` に並べる。検出はしない） |
| Inertia の共有データ | `app/Http/Middleware/HandleInertiaRequests.php` の `share()` | `bootstrap/app.go` の `share()` |
| Inertia のページ | `resources/js/pages/*.tsx`（小文字始まり: `welcome.tsx`） | `resources/js/pages/*.tsx`（大文字始まり: `Welcome.tsx`） |
| HTML の外枠 | `resources/views/app.blade.php` | `resources/views/app.html`（バイナリに埋め込む） |
| テスト | `tests/Feature/`、`tests/Unit/`（Pest） | `tests/feature/`（`go test`、`tests.New(t)`） |
| ローカルの DB など | `compose.yaml`（Sail: アプリ・pgsql・redis・mailpit。[10 章](10-broadcasting.md)で reverb を足した） | `compose.yaml`（pgsql・redis だけ。アプリは手元の Go で動かす） |

大きな違いは「登録のしかた」。PHP はディレクトリを走査したりサービスコンテナが型を見て解決したりと、置けば動くものが多い。Laravel Go は `bootstrap.Options()` に書いたものしか動かない（ジョブ・リスナー・コマンドは `All` に並べ忘れると動かない）。Go にはリフレクションで何でも解決する文化がなく、どこで何が組み立てられるかを型と import で追えるほうが Go らしいため。

## リクエストからレスポンスまで

| 段階 | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 起動 | リクエストごとに `public/index.php` → `bootstrap/app.php` でアプリを作る（PHP-FPM の場合） | 起動時に 1 回だけ `Options()` から組み立て、設定の間違いをまとめて検査してから待ち受ける。`services.New` も 1 回だけ |
| 入口 | HTTP カーネル（`Illuminate\Foundation\Http\Kernel`） | HTTP カーネル。標準の `*http.Request` を `web.Request` で包み、リクエスト ID を付け、アプリを context に入れる |
| ヘルスチェック | `health: '/up'` のルート | カーネルがミドルウェアより前に `/up` に答える |
| グローバルミドルウェア | `TrustProxies`、`ValidatePostSize`、`TrimStrings` など | セキュリティヘッダ、ホストの検査、CORS、文字列のトリム。ルーティングの前に走る |
| ルーティング | `routes/web.php` を照合 | `routes/web.go` を照合。合わなければ `public/` のファイル、なければ Fallback |
| ルートのミドルウェアグループ | `web` グループ（クッキー暗号化、セッション、CSRF）+ `HandleInertiaRequests` | `web` グループ（クッキー、セッション、CSRF）+ `auth.Session` + `inertia.Middleware` |
| 処理本体 | コントローラのメソッド（引数はコンテナが注入） | ハンドラ関数 `func(r *web.Request) *web.Response`。依存は `services.From(r)` で取る |
| エラー | 例外を投げると `withExceptions` の設定で描画 | `web.Fail(err)` を返すか panic すると、エラーページのレスポンスになる |
| 応答 | `Response` が逆順にミドルウェアを通って返る | 同じく逆順に通る。最後にカーネルが書き出し、`r.OnFinish` を実行してログを出す |

Laravel Go はアプリの状態をグローバル変数に置かず、リクエスト・ジョブ・コマンドの `context` に入れて運ぶ。PHP の `app()` や Facade に当たるものを Go では `config.From(r)`、`services.From(ctx)` のように context から取り出す。テストごとに別のアプリを作って並列に走らせられるのはこのため。

## 違いと理由

- **組み立てが明示的**: Go はコンパイル時に import と型で依存が決まるので、Laravel Go は `bootstrap.Options()` に並べたものだけを使う。PHP はオートロードとコンテナの自動解決があるので、置けば見つけてくれる
- **プロセスの寿命**: PHP（FPM）はリクエストごとにアプリを作り直す。Laravel Go は 1 プロセスが長く動くので、`services.New` で作ったものは全リクエストで共有され、ゴルーチン安全である必要がある
- **設定**: PHP は `config/*.php` に既定値と `env()` を書き、`config:cache` で固める。Laravel Go は環境変数をそのまま型付きで読み、起動時に検査する
- **雛形の中身の差**: PHP のスターターキットはログイン・登録・2 要素認証・設定画面まで入っている。Laravel Go の雛形はウェルカムページだけで、認証まわりは [02 章](02-auth.md)で足した

## 読むファイル

- Go: [`go/main.go`](../go/main.go)、[`go/bootstrap/app.go`](../go/bootstrap/app.go)、[`go/routes/web.go`](../go/routes/web.go)、[`go/handlers/welcome/welcome.go`](../go/handlers/welcome/welcome.go)、[`go/services/services.go`](../go/services/services.go)、[`go/tests/tests.go`](../go/tests/tests.go)
- PHP: [`php/bootstrap/app.php`](../php/bootstrap/app.php)、[`php/routes/web.php`](../php/routes/web.php)、[`php/app/Http/Middleware/HandleInertiaRequests.php`](../php/app/Http/Middleware/HandleInertiaRequests.php)、[`php/app/Providers/AppServiceProvider.php`](../php/app/Providers/AppServiceProvider.php)、[`php/tests/Pest.php`](../php/tests/Pest.php)
- Laravel Go の同梱ドキュメント: `go/.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` が出すディレクトリの `lifecycle.md`、`structure.md`
