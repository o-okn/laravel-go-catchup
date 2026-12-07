# 02. 認証: 登録・ログイン・メール確認とログイン必須のルート

## やりたいこと

- ユーザー登録・ログイン・ログアウト・メール確認を両方で動かす
- ログイン後のダッシュボード（Inertia のページ）を作り、ログインしていなければログイン画面へ、メールが未確認なら確認のお願いのページへ送る
- 開発中のメールは送らずに見えるところへ出す（Go は log メーラー、PHP は Mailpit）

| URL | 何をする | ルート名 | 誰が通れるか |
| --- | --- | --- | --- |
| `GET /register`、`POST /register` | 登録フォーム・登録 | `register`、`register.store` | ゲストだけ |
| `GET /login`、`POST /login` | ログインフォーム・ログイン | `login`、`login.store` | ゲストだけ |
| `POST /logout` | ログアウト | `logout` | ログイン済み |
| `GET /email/verify` | 「メールを確認してください」のページ | `verification.notice` | ログイン済み |
| `POST /email/verification-notification` | 確認メールの再送 | `verification.send` | ログイン済み（1 分 6 回まで） |
| `GET /email/verify/{id}/{hash}` | メールのリンクの行き先 | `verification.verify` | ログイン済み（署名付き、1 分 6 回まで） |
| `GET /dashboard` | ダッシュボード | `dashboard` | ログイン済みかつメール確認済み |

URL とルート名は両方でそろえてある。PHP はスターターキット（Fortify）の名前、Go は Laravel Go のドキュメントが決めている名前（下の「ルート名で結び付く」）で、たまたまほぼ同じ。

## 仕組み: セッション・ガード・ミドルウェア

### Laravel（PHP）ではこう

- **セッション**: `web` ミドルウェアグループの `StartSession` がクッキーからセッションを読む。中身は `SESSION_DRIVER=database` なので `sessions` テーブル
- **ガード**: 「このリクエストは誰か」を決める部品。[`config/auth.php`](../php/config/auth.php) に `web` ガード（driver `session`、provider `users` = Eloquent の `User`）が 1 つある。ガードはセッションに入っているユーザー ID を読んで `User` を引く
- **ミドルウェア**: `auth`（`Authenticate`。ゲストなら `login` へリダイレクト）、`verified`（`EnsureEmailIsVerified`。未確認なら `verification.notice` へ）、`guest`（`RedirectIfAuthenticated`。ログイン済みならホームへ）。どれもフレームワークが別名を登録済みなので、ルートに文字列で付けるだけ

`auth()` / `Auth::` はガードの窓口で、`Auth::attempt()`、`Auth::login()`、`Auth::logout()`、`Auth::user()` はすべて既定のガード（`web`）に対する操作。

### Laravel Go ではこう

- **セッション**: 同じく `web` グループで `StartSession` が動く（`.env` の `SESSION_DRIVER=database`）
- **ガード**: 雛形の [`bootstrap/app.go`](../go/bootstrap/app.go) が `web` グループに `auth.Session[models.User]{}` を入れている。これが PHP の `web` ガードにあたり、毎リクエストでセッションからユーザーを引く。型引数でユーザーの型を決めるので、設定ファイルはない。アプリに 1 つだけ置く（管理者などは `User` の役割で表す）

```go
m.Web.Append(auth.Session[models.User]{})
```

- **ミドルウェア**: `auth.Authenticate{}`（ゲストなら `login` へ）、`auth.RequireVerifiedEmail{}`（未確認なら `verification.notice` へ）、`auth.RedirectIfAuthenticated{}`（ログイン済みなら `dashboard` へ）。文字列の別名ではなく値として渡す

### 違いと理由

- PHP は「ガード」が設定（`config/auth.php`）で、複数のガードを名前で切り替えられる。Laravel Go はガードがミドルウェアそのもので、セッションのガードは 1 つ。トークン認証のような別の入口は `auth.Via(関数)` という「リクエストガード」を足す（API の章で使う）
- ミドルウェアを付けるのが PHP は文字列（`'auth'`、`'verified'`）、Go は型の値（`auth.Authenticate{}`）。Go はコンパイル時に名前の打ち間違いが分かる

## スターターキット・雛形が用意しているもの

### Laravel（PHP）: React スターターキット（Fortify）

スターターキットは認証をほぼ全部入れてくる。この issue で足したのはテストだけ。

| 何 | どこ |
| --- | --- |
| 登録・ログイン・ログアウト・メール確認・パスワードリセット・2 要素認証・パスキーのルートとコントローラー | Fortify パッケージの中（`vendor/laravel/fortify/routes/routes.php`）。アプリにはコントローラーが無い |
| どの機能を使うか | [`config/fortify.php`](../php/config/fortify.php) の `features`（`registration()`、`emailVerification()` など） |
| 各画面に何を描くか（Inertia のページ名と props） | [`app/Providers/FortifyServiceProvider.php`](../php/app/Providers/FortifyServiceProvider.php) の `Fortify::loginView(...)` など |
| 登録時の検証と保存 | [`app/Actions/Fortify/CreateNewUser.php`](../php/app/Actions/Fortify/CreateNewUser.php) |
| ログインの回数制限（1 分 5 回、メール + IP ごと） | `FortifyServiceProvider` の `RateLimiter::for('login', ...)` |
| メール確認を必須にする | [`app/Models/User.php`](../php/app/Models/User.php) が `implements MustVerifyEmail`。登録で `Registered` イベントが出て、フレームワークのリスナーが確認メールを送る |
| ログイン後のページと `auth` + `verified` のルートグループ | [`routes/web.php`](../php/routes/web.php) |
| React のページ | [`resources/js/pages/auth/`](../php/resources/js/pages/auth/)（`login.tsx`、`register.tsx`、`verify-email.tsx` など）と `dashboard.tsx` |
| テスト | [`tests/Feature/Auth/`](../php/tests/Feature/Auth/)、[`tests/Feature/DashboardTest.php`](../php/tests/Feature/DashboardTest.php) |

開発中のメールは Sail の Mailpit（`.env` の `MAIL_MAILER=smtp`、`MAIL_HOST=mailpit`）に届き、http://localhost:8025 で読める。

### Laravel Go: `laravel new --go` の雛形

雛形にあるのは土台だけで、画面とルートはアプリが書く（ドキュメントにもそう書いてある）。

| 何 | 雛形にあったか |
| --- | --- |
| `User` モデル（`Password`・`RememberToken` は `json:"-"`）、`users` テーブル、`models.CurrentUser` | あった |
| `auth.Session[models.User]{}` を `web` グループに入れる | あった |
| `factories.User`（パスワードは `password`）と `factories.Unverified` 状態 | あった |
| ルート・ハンドラー・React のページ・`auth.user` の共有 | **無い。この issue で足した** |

足したもの:

| 何 | どこ |
| --- | --- |
| ルート | [`routes/web.go`](../go/routes/web.go) |
| ログイン・ログアウト | [`handlers/sessions/sessions.go`](../go/handlers/sessions/sessions.go) |
| 登録 | [`handlers/registrations/registrations.go`](../go/handlers/registrations/registrations.go) |
| メール確認（お願いのページ・再送・リンクの行き先） | [`handlers/verification/verification.go`](../go/handlers/verification/verification.go) |
| ダッシュボード | [`handlers/dashboard/dashboard.go`](../go/handlers/dashboard/dashboard.go) |
| 確認メールの宛先（`User.MailAddress`） | [`models/user.go`](../go/models/user.go) |
| 全ページに `auth.user` を渡す | [`bootstrap/app.go`](../go/bootstrap/app.go) の `share` |
| React のページ・レイアウト | [`resources/js/pages/auth/`](../go/resources/js/pages/auth/)、[`pages/Dashboard.tsx`](../go/resources/js/pages/Dashboard.tsx)、[`layouts/`](../go/resources/js/layouts/)、[`types/global.d.ts`](../go/resources/js/types/global.d.ts) |
| テスト | [`tests/feature/auth_test.go`](../go/tests/feature/auth_test.go)、[`dashboard_test.go`](../go/tests/feature/dashboard_test.go)、[`email_verification_test.go`](../go/tests/feature/email_verification_test.go) |

開発中のメールは雛形の既定の `MAIL_MAILER=log` のまま。メールはキューに積まれ、ワーカー（`laravel dev` が一緒に起動する）が送るときにアプリのログへ件名と本文（確認リンクを含む）を出す。

### 違いと理由

PHP はパッケージ（Fortify）が認証の処理を持ち、アプリは「画面」と「検証ルール」を差し込むだけ。Laravel Go は認証の部品（`auth.Attempt`、`auth.Login`、`auth.SendVerificationLink`、`auth.VerifyEmail` などの関数とミドルウェア）だけを持ち、ハンドラーはアプリが書く。Go 版のハンドラーは数十行ずつで、処理の流れがアプリのコードとして全部見える。

## 登録

### Laravel（PHP）ではこう

Fortify の `RegisteredUserController` が [`CreateNewUser`](../php/app/Actions/Fortify/CreateNewUser.php) を呼び、`Registered` イベントを出してログインさせ、`fortify.home`（`/dashboard`）へ送る。

```php
Validator::make($input, [
    ...$this->profileRules(),          // name: required|string|max:255, email: required|email|max:255|unique
    'password' => $this->passwordRules(), // required|string|Password::default()|confirmed
])->validate();

return User::create([
    'name' => $input['name'],
    'email' => $input['email'],
    'password' => $input['password'], // モデルの 'hashed' キャストがハッシュにする
]);
```

### Laravel Go ではこう

[`handlers/registrations/registrations.go`](../go/handlers/registrations/registrations.go):

```go
type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	// ...
	hashed, err := hash.Make(r, form.Password)
	// ...
	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil { ... }
	if err := auth.Login(r, &user, false); err != nil { ... }
	if err := auth.SendVerificationLink(r, &user); err != nil { ... }

	return web.RedirectRoute("dashboard")
}
```

### 違いと理由

- パスワードのハッシュ: PHP はモデルのキャスト（`'password' => 'hashed'`）が保存時にやる。Go は `hash.Make` を自分で呼ぶ
- 確認メール: PHP はイベント（`Registered`）とフレームワークのリスナーで「間接的に」送られる。Go は `auth.SendVerificationLink` を直接呼ぶ
- メールの小文字化: PHP は `fortify.lowercase_usernames` でログイン時に小文字にする。Go は `transform:"lowercase"` タグで登録とログインの両方の入力を小文字にする（Postgres の文字列比較は大文字小文字を区別するため）
- パスワードの強さ: PHP の `Password::default()` は本番だけ厳しくなる（[`AppServiceProvider`](../php/app/Providers/AppServiceProvider.php)）。Go の `rule.Password` は既定で 8 文字以上。強くするなら `laravel.Options` の `Password` で一か所で決められる
- 登録の後はどちらも `/dashboard` へリダイレクトし、メールが未確認なので `verified` / `RequireVerifiedEmail` が `/email/verify` へ送り直す

## ログインとログアウト

### Laravel（PHP）ではこう

Fortify の `AuthenticatedSessionController` がやる。中身は `Auth::attempt($credentials, $remember)` と、成功したらセッション ID の振り直し、`/dashboard`（または元々行こうとしていたページ）へのリダイレクト。失敗するとバリデーションエラーとして `email` にメッセージが付く。回数制限は `throttle:login` ミドルウェアで、超えると 429。

### Laravel Go ではこう

[`handlers/sessions/sessions.go`](../go/handlers/sessions/sessions.go):

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	// ...
	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		// 失敗したときだけ数える
		if hitErr := rate.Hit(r, key, limit); hitErr != nil { ... }
		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil { ... }

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil { ... }
	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
```

`auth.Attempt` はユーザーを探し、パスワードを照合し、セッション ID を振り直してログインさせる。間違っていればバリデーションエラー（`email` に「These credentials do not match our records.」）を返すので、`web.Fail` に渡せばフォームへ戻ってエラーが出る。`Remember` が true なら `remember_web` クッキー（400 日）が付く。

### 違いと理由

- 回数制限: PHP はミドルウェア（`throttle:login`）で、成功・失敗に関係なくリクエストを数え、超えると 429 のページ。Go はハンドラーの中で `rate.Check` / `rate.Hit` / `rate.Clear` を呼び、**失敗だけ**を数えて成功で消す。超えたときは 429 ではなく `email` のバリデーションエラーとしてフォームに出す（Laravel Go のドキュメントのやり方）
- ログアウト後: Go は `inertia.ClearHistory` も呼ぶ。履歴の暗号化（`EncryptHistory`）を有効にしたときに、ブラウザの「戻る」でログイン中のページが見えないようにするため。今は暗号化を有効にしていないので何もしないが、ドキュメントの書き方に合わせて呼んでおく

## メール確認

### Laravel（PHP）ではこう

`User` が `MustVerifyEmail` を実装していれば、登録時に確認メールが出る。Fortify が `verification.notice`・`verification.verify`（`signed` と `throttle:6,1` 付き）・`verification.send` のルートを持つ。リンクは `URL::temporarySignedRoute` で作られ、60 分有効、パスに `{id}` と `{hash}`（メールアドレスの sha1）を持つ。

### Laravel Go ではこう

ルート 3 つを `Authenticate` の内側に置き、名前を `verification.notice` / `verification.verify` にする。[`routes/web.go`](../go/routes/web.go):

```go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Post("/logout", sessions.Destroy).Name("logout")

	route.Get("/email/verify", verification.Notice).Name("verification.notice")
	route.Post("/email/verification-notification", verification.Resend).Name("verification.send").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
	route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
})
```

リンクの行き先では `auth.VerifyEmail` を呼ぶだけ。署名・期限・「ログイン中のユーザーの今のアドレス宛てか」を確かめて `email_verified_at` を入れる。期限切れや他人のリンクは 403 のエラーページを出す代わりに、お願いのページへ戻してメッセージを出している（[`handlers/verification/verification.go`](../go/handlers/verification/verification.go)）。

確認メールは `User` の `MailAddress()` が返す宛先へ送られるので、`models/user.go` に足した。無いと `auth.SendVerificationLink` の呼び出しがコンパイルエラーになる（型引数の制約で `mail.Recipient` を要求している）。

### 違いと理由

- PHP はモデルにインターフェース（`MustVerifyEmail`）を付けると「メール確認が要るモデル」になる。Go は `EmailVerifiedAt` フィールドと `MailAddress()` メソッドがあればよく、メール確認が要るかどうかはルートに `RequireVerifiedEmail` を付けるかどうかで決まる
- Go は `verification.verify` のルートに `{id}` か `{hash}` が無いと起動しない。名前で結び付いているものは起動時に検査される

## ログイン必須のルート

### Laravel（PHP）ではこう

[`routes/web.php`](../php/routes/web.php)（スターターキットのまま）:

```php
Route::middleware(['auth', 'verified'])->group(function () {
    Route::inertia('dashboard', 'dashboard')->name('dashboard');
});
```

### Laravel Go ではこう

[`routes/web.go`](../go/routes/web.go):

```go
route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
	route.Get("/dashboard", dashboard.Show).Name("dashboard")
})
```

ゲスト専用（ログインフォームなど）は `auth.RedirectIfAuthenticated{}` のグループに入れる。`RequireVerifiedEmail` はログイン中のユーザーを読むので、必ず `Authenticate` の後ろに置く。

### ルート名で結び付く

どちらも、ミドルウェアがリダイレクト先を**ルート名**で探す。

| ルート名 | 使う側 |
| --- | --- |
| `login` | `auth` / `Authenticate`（ゲストの行き先） |
| `dashboard`（Go は無ければ `home`、その次に `/`） | `guest` / `RedirectIfAuthenticated`（ログイン済みの行き先）、Go の `auth.RedirectIntendedRoute("dashboard")` |
| `verification.notice` | `verified` / `RequireVerifiedEmail` |
| `verification.verify` | 確認メールのリンクを作るとき |

`Authenticate` はゲストを送る前に元の URL をセッションに覚えておくので、ログイン後は `auth.RedirectIntendedRoute`（PHP は `redirect()->intended()`）で元のページへ戻れる。

## 現在のユーザーの取り方

| 場所 | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| ハンドラー / コントローラー | `$request->user()`、`auth()->user()`、`Auth::user()` | `r.User[models.User]()`、または `models.CurrentUser(r)` |
| ハンドラーから呼ぶ関数・リスナー | `auth()->user()`（どこからでも） | `models.CurrentUser(ctx)`（`ctx` を渡す） |
| ログインしているか | `auth()->check()` | `auth.Check(ctx)` |
| ID だけ | `auth()->id()`（int） | `auth.ID(ctx)`（**文字列**。ゲストは `""`） |
| React のページ | `usePage().props.auth.user`（`HandleInertiaRequests::share`） | `usePage().props.auth.user`（`bootstrap/app.go` の `share`） |
| キューのジョブ | ログインユーザーは無い。ジョブにユーザーを持たせる | 同じ。`auth.User` は**パニック**する。必要なら `auth.WithUser(ctx, &user)` |

Go の `models.CurrentUser` は雛形が `models/user.go` に置いている `auth.User[User](ctx)` の薄い包み。`*web.Request` は `context.Context` を満たすので、ハンドラーでは `models.CurrentUser(r)` と書ける。ゲストなら `nil`、`Authenticate` の内側なら必ず非 nil。

```go
// Go: models/user.go（雛形）
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
```

```go
// Go: bootstrap/app.go（この issue で auth.user を足した）
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}, nil
}
```

`"auth.user"` のようにドット区切りのキーは、ページでは `auth: { user: ... }` という入れ子になる。`Password` と `RememberToken` は `json:"-"` なので props に出ない（テストで `AssertPropMissing("auth.user.password")` を確かめている）。PHP は `User` の `#[Hidden]`（`password`、`remember_token`、2 要素認証の秘密）で同じことをしている。

### 違いと理由

PHP の `auth()` はグローバルなヘルパーで、どこからでも今のリクエストのユーザーが取れる。Go はグローバルな状態を持たないので、ユーザーは `context.Context` に入っていて、`ctx` を引数で受け取った関数だけが読める。

## テスト

### ログイン済みでリクエストする

| | Laravel（PHP、Pest） | Laravel Go |
| --- | --- | --- |
| ログイン済みで送る | `$this->actingAs($user)->get(...)` | `client.ActingAs(&user).Get(...)` |
| 確認済みのユーザー | `User::factory()->create()` | `client.Create(factories.User)` |
| 未確認のユーザー | `User::factory()->unverified()->create()` | `client.Create(factories.User.State(factories.Unverified))` |
| ログインしたか | `$this->assertAuthenticated()` / `assertGuest()` | `.AssertAuthenticated()` / `.AssertAuthenticatedAs(&user)` / `.AssertGuest()`（レスポンスに付ける） |
| フォームのエラー | `->assertSessionHasErrors('email')` | `.AssertInvalid("email")` |
| フラッシュ | `->assertSessionHas('status', ...)` | `.AssertFlash("status", ...)`（`inertia.Flash` のとき） |
| メール | `Notification::fake()` → `Notification::assertSentTo($user, VerifyEmail::class)` | `emails := mailtest.New(client)` → `emails.Queued[auth.VerificationEmail]()` |

ファクトリーのパスワードはどちらも `password`。

Go の `ActingAs` はセッションを通さずにユーザーを渡すので、`ActingAs` で送ったリクエストに `AssertAuthenticated` を付けても「ゲスト」と判定される。ログインそのものを確かめるときは本当に `POST /login` を送る（テストクライアントはクッキーを持ち回るので、次のリクエストもログイン済みになる）。

### 両方で確かめていること

- 登録できる（Go は確認メールがキューに積まれることも、PHP は `VerifyEmail` 通知が送られることも）
- 使用済みのメールアドレスでは登録できない
- ログインできる
- 間違ったパスワードでは入れない（`email` にエラー）
- 未ログインならダッシュボードからログイン画面へ、未確認なら確認のお願いのページへ
- ダッシュボードに `auth.user` が渡り、パスワードは渡らない
- メール確認のリンクで確認済みになる

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Login|LogIn|LogOut|Remember|Regist|Dashboard|Verif'

# PHP
cd php && ./vendor/bin/sail artisan test --filter='Auth|Dashboard'
```

ブラウザで: Go は `laravel dev` のあと http://127.0.0.1:8000/register で登録し、ターミナルのログに出る「Verify your email address」のリンクを開く。PHP は http://localhost:8080/register で登録し、Mailpit（http://localhost:8025）のメールのリンクを開く。

## 読むファイル

- Go: [`routes/web.go`](../go/routes/web.go)、[`handlers/sessions/`](../go/handlers/sessions/)、[`handlers/registrations/`](../go/handlers/registrations/)、[`handlers/verification/`](../go/handlers/verification/)、[`bootstrap/app.go`](../go/bootstrap/app.go)、[`models/user.go`](../go/models/user.go)、[`tests/feature/auth_test.go`](../go/tests/feature/auth_test.go)
- PHP: [`routes/web.php`](../php/routes/web.php)、[`config/fortify.php`](../php/config/fortify.php)、[`app/Providers/FortifyServiceProvider.php`](../php/app/Providers/FortifyServiceProvider.php)、[`app/Actions/Fortify/CreateNewUser.php`](../php/app/Actions/Fortify/CreateNewUser.php)、[`config/auth.php`](../php/config/auth.php)、[`tests/Feature/Auth/`](../php/tests/Feature/Auth/)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `authentication.md`、`verification.md`、`rate-limiting.md`、`inertia.md#shared-data`
