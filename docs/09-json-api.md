# 09. JSON API: トークン認証・レスポンスの形・エラー

## やりたいこと

画面（Inertia）とは別に、外から使える JSON API を作る。スクリプトや別のアプリが **API トークン**を `Authorization: Bearer <token>` で送って使う。

| 操作 | メソッドとパス | ルート名 |
| --- | --- | --- |
| トークンを発行（メールアドレスとパスワードで） | `POST /api/tokens` | `api.tokens.store` |
| 使っているトークンを無効にする | `DELETE /api/tokens/current` | `api.tokens.destroy` |
| 自分のプロジェクト一覧 | `GET /api/projects` | `api.projects.index` |
| タスク一覧（15 件ずつ） | `GET /api/projects/{project}/tasks` | `api.projects.tasks.index` |
| タスクを作る | `POST /api/projects/{project}/tasks` | `api.projects.tasks.store` |
| タスクを更新（送った項目だけ） | `PATCH /api/projects/{project}/tasks/{task}` | `api.projects.tasks.update` |

決めたこと（両方同じ）:

- トークンの発行以外は**トークン必須**。無い・違うトークンは `401 {"message": "Unauthenticated."}`
- メールアドレスが未確認のユーザーは `403`（画面と同じく確認済みのユーザーだけが使える）
- **メンバーでないプロジェクトは `403`**。画面は「あるかどうかも見せない」ために `404` にしている（[03 章](03-crud-and-policy.md)）が、API は issue の指定どおり `403`。存在しないプロジェクト・他のプロジェクトのタスクは `404`
  - 1 つだけ順番の違いで結果が分かれる: **非メンバーが、そのプロジェクトに無いタスクを `PATCH` したとき**、PHP は `404`（`->scoped()` のルートモデルバインディングがミドルウェアの段階でタスクを引くので、Form Request の `authorize` より先に落ちる）、Go は `403`（ハンドラで先にプロジェクトのメンバーかを見てからタスクを引く）。どちらもタスクの中身は見せないので、そろえていない
- 検証エラーは `422 {"message": ..., "errors": {"field": ["..."]}}`
- レート制限: トークン発行は IP ごとに 1 分 6 回、それ以外はユーザーごとに 1 分 60 回（超えると `429`）
- レスポンスはモデルをそのまま出さず、**出す項目を決めた型**を通す。ユーザーは `id` と `name` だけ（メールアドレスを出さない）
- 1 件は `{"data": {...}}`、一覧も `{"data": [...]}` で包む
- タスクの作成・更新で担当者が変わったら、画面と同じく `TaskAssigned` を出してメールを送る（[06 章](06-events-queues-mail.md)）

## Laravel（PHP）ではこう

### Sanctum を入れる: `install:api`

```sh
./vendor/bin/sail artisan install:api
```

これ 1 つで次が入る:

- `laravel/sanctum`（composer）と [`config/sanctum.php`](../php/config/sanctum.php)
- [`routes/api.php`](../php/routes/api.php) と、それを読む `api:` の行（[`bootstrap/app.php`](../php/bootstrap/app.php)）。`routes/api.php` のルートは `/api` が前に付き、`api` ミドルウェアグループ（セッションなし）で動く
- `personal_access_tokens` テーブルのマイグレーション（`tokenable`（ポリモーフィック）・`name`・`token`（ハッシュ）・`abilities`・`last_used_at`・`expires_at`）

あとは User に `HasApiTokens` を足す（install:api が最後に「足して」と言う）。

```php
class User extends Authenticatable implements MustVerifyEmail, PasskeyUser
{
    use HasApiTokens, HasFactory, Notifiable, PasskeyAuthenticatable, TwoFactorAuthenticatable;
```

`config/sanctum.php` の `stateful` の行は phpstan（level 7）が `env()` の `bool|string` で落とすので、Laravel 自身の `config/app.php` と同じく `(string) env(...)` にした。

### トークンを発行する

`make:controller Api/TokenController` と `make:request Api/StoreTokenRequest`。Sanctum のドキュメントの「モバイルアプリ向けのトークン発行」の形そのまま:

```php
public function store(StoreTokenRequest $request): JsonResponse
{
    $credentials = $request->validated();
    $user = User::where('email', $credentials['email'])->first();

    if (! $user || ! Hash::check($credentials['password'], $user->password)) {
        throw ValidationException::withMessages([
            'email' => 'The provided credentials are incorrect.',
        ]);
    }

    return response()->json([
        'token' => $user->createToken($credentials['device_name'])->plainTextToken,
    ], 201);
}

public function destroy(Request $request): Response
{
    $request->user()->currentAccessToken()->delete();

    return response()->noContent();
}
```

- `createToken()` はランダムな 40 文字を作り、**SHA-256 のハッシュだけ**を DB に入れる。返す `plainTextToken` は `"<行の id>|<40 文字>"`。受け取ったときは `|` の前の id で行を引いてハッシュを比べる
- 平文は発行したこの 1 回しか取れない
- `auth:sanctum` で入ったリクエストでは `currentAccessToken()` が使っているトークンの行

### ルートとレート制限

[`routes/api.php`](../php/routes/api.php):

```php
Route::post('tokens', [TokenController::class, 'store'])
    ->middleware('throttle:6,1')
    ->name('api.tokens.store');

Route::middleware(['auth:sanctum', 'verified', 'throttle:api'])->name('api.')->group(function () {
    Route::delete('tokens/current', [TokenController::class, 'destroy'])->name('tokens.destroy');

    Route::apiResource('projects', ProjectController::class)->only('index');
    Route::apiResource('projects.tasks', TaskController::class)->only(['index', 'store', 'update'])->scoped();
});
```

- `auth:sanctum` がトークンを調べる。トークンが無ければ例外 → JSON の `401`（`bootstrap/app.php` の `shouldRenderJsonWhen` で `api/*` はいつも JSON）
- `verified` は JSON のリクエストには `403` を返す
- `apiResource` は `create` / `edit`（フォーム画面）の無い resource。`->scoped()` で他のプロジェクトのタスクは `404`
- ルート名は画面の `projects.tasks.index` とぶつかるので `api.` を付けた
- `throttle:api` の `api` は名前付きのリミッター。Laravel 11 以降の雛形には無いので [`AppServiceProvider`](../php/app/Providers/AppServiceProvider.php) で作る:

```php
RateLimiter::for('api', fn (Request $request) => Limit::perMinute(60)->by($request->user()?->id ?: $request->ip()));
```

### レスポンスの形: API Resource と Resource Collection

`make:resource UserResource` / `ProjectResource` / `TaskResource` と、`make:resource TaskCollection`（名前が `Collection` で終わると ResourceCollection になる）。

[`app/Http/Resources/TaskResource.php`](../php/app/Http/Resources/TaskResource.php):

```php
public function toArray(Request $request): array
{
    return [
        'id' => $this->id,
        'project_id' => $this->project_id,
        'title' => $this->title,
        'body' => $this->body,
        'status' => $this->status,
        'priority' => $this->priority,
        'due_at' => $this->due_at,
        'assignee' => $this->whenLoaded('assignee', fn (User $assignee) => UserResource::make($assignee)),
        'created_at' => $this->created_at,
        'updated_at' => $this->updated_at,
    ];
}
```

- `$this->id` などはラップしているモデルに素通しされる（`@mixin Task` で phpstan に教える）
- `whenLoaded('assignee', fn ...)`: 読み込んでいなければキーごと消え、読み込んでいて `null` なら `null`、いれば `UserResource`。`preventLazyLoading` が有効なので、読み忘れはテストで例外になる代わりにキーが消える。コントローラで必ず `with('assignee')` / `load('assignee')` する
- `whenCounted('members')`（ProjectResource）も同じ考え方で、`withCount` したときだけ出る
- enum は値（`"todo"`, `3`）、日時は `"2026-12-24T23:59:59.000000Z"` になる

[`app/Http/Resources/TaskCollection.php`](../php/app/Http/Resources/TaskCollection.php) は `TaskResource` を名前から見つけて各要素に使う。ページネータを渡すと、`toArray` が返す `data` の横に `links` と `meta` を足す:

```php
return new TaskCollection(
    $project->tasks()->with('assignee')->orderByDesc('id')->paginate(15),
);
```

```json
{
    "data": [{ "id": 17, "title": "...", "assignee": { "id": 1, "name": "..." }, "...": "..." }],
    "links": { "first": "...?page=1", "last": "...?page=2", "prev": null, "next": "...?page=2" },
    "meta": { "current_page": 1, "from": 1, "last_page": 2, "links": [...], "path": "...", "per_page": 15, "to": 15, "total": 17 }
}
```

プロジェクト一覧はページ分けしないので `ProjectResource::collection($projects)`（その場で作る AnonymousResourceCollection）で足りる。

1 件のときは `TaskResource::make($task)` を返すだけ。**作ったばかりのモデル（`wasRecentlyCreated`）なら Resource が自分で `201`** にする。

### 認可: 画面の Form Request を継承して 403 に

検証規則と `taskAttributes()`（期限を 23:59:59 にする）は画面の [`StoreTaskRequest`](../php/app/Http/Requests/StoreTaskRequest.php) / `UpdateTaskRequest` と同じ。`make:request Api/StoreTaskRequest` で作ったクラスを画面用のものの子にして、`authorize` だけ替えた:

```php
class StoreTaskRequest extends WebStoreTaskRequest
{
    public const NOT_A_MEMBER = 'You are not a member of this project.';

    public function authorize(): Response
    {
        return Gate::allows('view', $this->project())
            ? Response::allow()
            : Response::deny(self::NOT_A_MEMBER);
    }
}
```

`ProjectPolicy::view` は非メンバーを `denyAsNotFound()` にするので、そのまま `Gate::inspect` を返すと `404` になる。「見てよいか」は `Gate::allows` で使い、断り方だけ API 用にした。Form Request の無い `index` は `abort_if(Gate::denies('view', $project), 403, ...)`。

### エラーの返し方

自分では何も書いていない。`api/*` のリクエストでは Laravel が例外を JSON にする:

| 例外 | ステータス | 本文 |
| --- | --- | --- |
| `AuthenticationException`（`auth:sanctum`） | 401 | `{"message": "Unauthenticated."}` |
| `AuthorizationException`（`Response::deny` / `abort(403)`） | 403 | `{"message": "You are not a member of this project."}` |
| `ModelNotFoundException`（ルートモデルバインディング） | 404 | `{"message": "No query results for model [App\Models\Project] 999"}` |
| `ValidationException` | 422 | `{"message": "...", "errors": {...}}` |
| `ThrottleRequestsException` | 429 | `{"message": "Too Many Attempts."}` |

## Laravel Go ではこう

### トークン認証: 用意されているのは「リクエストガード」まで

Laravel Go v0.2.0 には Sanctum に当たるもの（トークンのテーブル・発行・`HasApiTokens`）は**無い**。同梱ドキュメントの [`authentication.md#stateless-authentication`](https://laravel.com/go/docs/authentication#stateless-authentication) にあるのは:

- **リクエストガード**: リクエストを見てユーザーを返す関数 `func(r *web.Request) (*models.User, error)`。`nil` を返すと `401`
- `auth.Via(guard)` ミドルウェアがそれを毎回呼び、見つかったユーザーを `r.User` / `models.CurrentUser` / `auth.Can` から使えるようにする
- `r.BearerToken()` で `Authorization: Bearer` の値が取れる
- 「トークンそのものではなく SHA-256 のハッシュを保存せよ」という指針と、`users.api_token` 列を使う例

なので、Sanctum の `personal_access_tokens` の必要な分だけを自分で作った（依存は足していない）:

[`database/migrations/2026_12_08_000008_create_api_tokens_table.go`](../go/database/migrations/2026_12_08_000008_create_api_tokens_table.go):

```go
return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
	table.ID()
	table.ForeignID("user_id").Constrained().CascadeOnDelete()
	table.Text("name")
	table.String("token").Length(64).Unique()
	table.Timestamp("last_used_at").Nullable()
	table.Timestamps()
})
```

1 人が複数のトークン（端末ごと）を持てるよう、ドキュメントの例の「users に 1 列」ではなく別テーブルにした。モデルは [`models/api_token.go`](../go/models/api_token.go)（`Token` は `json:"-"`、表名は `TableName()` で `api_tokens` と明示）。

発行は [`actions/apitokens.go`](../go/actions/apitokens.go):

```go
func IssueAPIToken(ctx context.Context, user *models.User, name string) (string, error) {
	plain := str.Random(40)

	token := models.APIToken{UserID: user.ID, Name: name, Token: HashAPIToken(plain)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

func HashAPIToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
```

`str.Random` は `crypto/rand` から作る（[`strings.md#random-strings-and-identifiers`](https://laravel.com/go/docs/strings#random-strings-and-identifiers)）。

ガードとトークンの発行・取り消しは [`handlers/api/tokens/tokens.go`](../go/handlers/api/tokens/tokens.go):

```go
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		With("user").
		WhereEq("token", actions.HashAPIToken(plain)).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": date.Now(r)}); err != nil {
		return nil, err
	}

	return token.User, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	// ...
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	// ...
	if user == nil {
		return web.Invalid("email", "The provided credentials are incorrect.")
	}

	token, err := actions.IssueAPIToken(r, user, form.DeviceName)
	// ...
	return web.Created(map[string]string{"token": token})
}
```

- パスワードの確認は `auth.Validate`（ログインさせずに照合だけする。API のルートにはセッションが無いので `auth.Attempt` / `auth.Login` はエラーになる）
- `Destroy` は送られてきたトークンのハッシュで行を消す

### ルートとレート制限

[`routes/api.go`](../go/routes/api.go)。`laravel.Options.Routes.API` に渡した関数のルートは `/api` が前に付き、セッション・CSRF の無い `api` グループで動き、エラーはいつも JSON になる:

```go
route.Post("/tokens", tokens.Store).Name("api.tokens.store").
	Middleware(middleware.ThrottlePerMinute(6).WithBucket("api-tokens"))

route.Middleware(
	auth.Via(tokens.User),
	auth.RequireVerifiedEmail{},
	middleware.ThrottlePerMinute(60).WithBucket("api"),
).Name("api.").Group(func(route *routing.Router) {
	route.Delete("/tokens/current", tokens.Destroy).Name("tokens.destroy")

	route.Resource("projects", routing.Resource{Index: projects.Index})
	route.Prefix("/projects/{project}").Name("projects.").Resource("tasks", routing.Resource{
		Index:  tasks.Index,
		Store:  tasks.Store,
		Update: tasks.Update,
	})
})
```

- **順番が意味を持つ**。`auth.Via` が先にユーザーを決めるので、後ろの `RequireVerifiedEmail`（JSON には `403`）と `Throttle`（ログイン中はユーザー ID ごと、ゲストは IP ごと）がそのユーザーを使える（`rate-limiting.md#how-requests-are-counted`）
- `Throttle` は「同じ上限のルートは数を共有する」ので、画面側の `ThrottlePerMinute(6)` と混ざらないよう `WithBucket` で名前を分けた
- PHP の `throttle:api` のような名前付きリミッターは無く、ミドルウェアの値をそのまま書く

### レスポンスの形: 構造体と JSON タグ

API Resource に当たるものは無い。**出す項目だけを持つ構造体**を [`handlers/api/api.go`](../go/handlers/api/api.go) に書き、モデルから詰め替える:

```go
type Data[T any] struct {
	Data T `json:"data"`
}

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Task struct {
	ID        int64             `json:"id"`
	ProjectID int64             `json:"project_id"`
	Title     string            `json:"title"`
	Body      *string           `json:"body"`
	Status    models.TaskStatus `json:"status"`
	Priority  models.Priority   `json:"priority"`
	DueAt     *time.Time        `json:"due_at"`
	Assignee  *User             `json:"assignee"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func TaskFrom(task models.Task) Task {
	return Task{
		ID:       task.ID,
		// ...
		Assignee: UserFrom(task.Assignee),
	}
}
```

- モデルの `models.User` にも `json` タグはあるが、`email` などが出てしまう。モデルに列を足したとき勝手に API に出ないよう、API は別の型にした
- `Assignee *User` は `omitzero` を付けないので、担当者なしは `"assignee": null`（キーは消えない）。PHP の `whenLoaded` のような「読み込んでいなければキーごと消す」は無く、読み忘れると `null` になる。`With("assignee")` / `model.Load(r, &task, "assignee")` を忘れないこと
- `{"data": ...}` で包むのは PHP に合わせた自分の型 `Data[T]`

一覧は、ページネータの `Map` で各要素を詰め替えて、そのまま `web.JSON` に渡す（[`handlers/api/tasks/tasks.go`](../go/handlers/api/tasks/tasks.go)）:

```go
tasks, err := model.Related[models.Task](&project, "tasks").
	With("assignee").
	OrderByDesc("id").
	Paginate(r, r.Page(perPage))
// ...
return web.JSON(tasks.Map(api.TaskFrom))
```

ページネータの JSON は **Laravel PHP の `paginate()` を素で JSON にしたときと同じ平らな形**で、Resource Collection の `links` / `meta` には分かれない:

```json
{
    "current_page": 1,
    "data": [{ "id": 17, "title": "...", "assignee": { "id": 1, "name": "..." } }],
    "first_page_url": "...?page=1",
    "from": 1,
    "last_page": 2,
    "last_page_url": "...?page=2",
    "links": [...],
    "next_page_url": "...?page=2",
    "path": "...",
    "per_page": 15,
    "prev_page_url": null,
    "to": 15,
    "total": 17
}
```

作ったときは `web.Created(...)`（`201`）、更新は `web.JSON(...)`（`200`）を自分で選ぶ。

### 認可と検証: 画面の入力型をそのまま使う

```go
func memberProject(r *web.Request) (models.Project, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return project, err
	}

	member, err := auth.Can(r, models.ViewProject(&project))
	if err != nil {
		return project, err
	}
	if !member {
		return project, auth.Deny("You are not a member of this project.")
	}

	return project, nil
}
```

`ViewProject` は非メンバーを `auth.DenyAsNotFound()` にするので、`auth.Authorize` に渡すと `404`。`auth.Can`（拒否は `false`、エラーは DB の失敗などだけ）で判定して、`auth.Deny` で `403` を返す。PHP の `Gate::allows` + `Response::deny` と同じ考え方。

検証は画面の [`handlers/tasks`](../go/handlers/tasks/tasks.go) の `NewTask` / `TaskChanges` を使う（`r.Validate` は JSON の本文も読む。`validation.Sometimes` なので `PATCH` で送らなかった項目は変えない）。パッケージ名が同じ `tasks` なので `webtasks "app/handlers/tasks"` と別名で import している。

画面と API で同じ処理になるよう、今回こう整理した:

- `NewTask.Task(projectID, creatorID)` / `TaskChanges.Values()`: 入力からモデル・更新する値を作る（期限を 23:59:59 UTC にするのもここ）
- [`actions.CreateTask` / `actions.UpdateTask`](../go/actions/tasks.go): 保存して、担当者が変わったら `TaskAssigned` を出す（前は画面のハンドラの中にあった）

PHP は画面と API のコントローラに `TaskAssigned::dispatchIf(...)` を 1 行ずつ書いている（1 行なので共通化していない）。

### エラーの返し方

こちらも自分では書いていない。`web.Fail(err)` に渡したエラーを、API のルートでは Laravel Go が JSON にする:

| エラー | ステータス | 本文 |
| --- | --- | --- |
| ガードが `nil`（`auth.ErrUnauthenticated`） | 401 | `{"message": "Unauthenticated."}` |
| `auth.Deny("...")` / 未確認の `RequireVerifiedEmail` | 403 | `{"message": "..."}` |
| `model.FromRoute` などの見つからない（`*db.NotFoundError`） | 404 | `{"message": "Not Found"}`（`APP_DEBUG=true` では `db: no row in projects matched the query`） |
| `r.Validate` の失敗・`web.Invalid` | 422 | `{"message": "...", "errors": {...}}` |
| `Throttle` | 429 | `{"message": "Too Many Attempts."}` |

`APP_DEBUG=true` だと、500 のときに `error`（Go の型）や `trace` が増える（`errors.md`）。

## 違いと理由

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| トークン | Sanctum（`install:api`）。テーブル・発行・照合・`last_used_at`・期限・abilities まで入っている | リクエストガードの仕組みだけ。テーブル・発行・照合は自分で書く（今回 `api_tokens` と 30 行ほど） |
| トークンの形 | `"<id>\|<40 文字>"`。id で行を引いてからハッシュを比べる | 40 文字だけ。ハッシュの一意インデックスで引く |
| ガードの付け方 | `auth:sanctum`（`config/auth.php` のガード名） | `auth.Via(tokens.User)`（関数を渡す） |
| レスポンスの形 | `JsonResource::toArray` で配列を返す。`whenLoaded` / `whenCounted` で「読み込んだときだけ」 | 出す項目の構造体と `json` タグ。詰め替える関数を自分で書く |
| 一覧の包み方 | Resource が自動で `data` で包む | 自分の `Data[T]` で包む |
| ページネーション | Resource Collection は `data` / `links` / `meta` | ページネータの JSON（平ら。PHP の素の `paginate()` と同じキー） |
| 201 | 作ったばかりのモデルなら Resource が自動で | `web.Created` を自分で選ぶ |
| 名前付きレート制限 | `RateLimiter::for('api', ...)` → `throttle:api` | 無い。`ThrottlePerMinute(60).WithBucket("api")` をそのまま書く |
| 非メンバーへの 403 | Form Request の `authorize` を上書き（`Gate::allows` + `Response::deny`） | `auth.Can` + `auth.Deny` |

- **Sanctum を真似ず最小限にした**: abilities（トークンごとの権限）と期限は今回の API に要らないので作っていない。要るなら `api_tokens` に列を足してガードで見る
- **ページネーションの形はそろえていない**: どちらもそれぞれの標準のまま。Go で PHP の `links` / `meta` の形にしたければ、`Paginator` のメソッド（`CurrentPage()`, `Total()` など）から自分の型を作ればできる
- **画面は 404、API は 403**: issue の指定に合わせた。画面と同じ理由（存在を見せない）で API も 404 にしたいなら、PHP は `Gate::inspect('view', ...)` を返す、Go は `auth.Authorize(r, models.ViewProject(...))` にするだけ

## テスト

両方とも同じ組み合わせ: トークンの発行（正しいパスワード・違うパスワード・項目なし）、トークンなし / 違うトークンは `401`、取り消したトークンは `401`、未確認は `403`、プロジェクト一覧は自分のものだけ・形、タスク一覧のページ分けと形（担当者に `email` が無い）、非メンバーは `403`（一覧・作成・更新）、作成は `201` と形と通知、検証エラーは `422`、更新は送った項目だけ、他のプロジェクトのタスクは `404`。

### Laravel（PHP）

[`tests/Feature/ApiTest.php`](../php/tests/Feature/ApiTest.php):

- トークンは本物を作って送る: `$user->createToken('test')->plainTextToken` → `$this->withToken($token)->getJson(...)`。`Sanctum::actingAs($user)` でも入れるが、それだとガードを通らない
- 形は `assertJson(fn (AssertableJson $json) => ...)`。`has('data.0', fn ...)` の中で `etc()` を呼ばなければ、**書いていないキーがあると失敗する**（`email` などが紛れ込んだら気づける）
- トークンを消したあとの確認では `$this->app['auth']->forgetGuards()` が要る。テスト中はアプリが 1 つで、ガードが前のリクエストで見つけたユーザーを覚えているため
- 検証エラーは `assertJsonValidationErrors([...])`
- グローバル関数 `apiToken(User)` を足した（Pest のファイル間で共有）

### Laravel Go

[`tests/feature/api_test.go`](../go/tests/feature/api_test.go):

- 同じく本物のトークン: `apiToken(t, client, &user)`（`actions.IssueAPIToken` を呼ぶ）→ `client.WithToken(token).GetJSON(...)`。`client.ActingAs` はガードを通らない（`authentication.md#testing`）
- 形は `AssertJSONMatches(func(j *webtest.JSON) {...})`。`Etc()` を呼ばなければ書いていないキーで失敗する
- `PostJSON` / `PatchJSON` / `DeleteJSON`、`AssertCreated` / `AssertUnauthorized` / `AssertForbidden` / `AssertUnprocessable` / `AssertNoContent`、`AssertJSONPath` / `AssertJSONStructure`
- 毎リクエストガードを呼ぶので、PHP のような `forgetGuards` は要らない
- 足したヘルパー: `apiToken` `apiTasksPath` `apiTaskPath`

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait、go run . migrate してから）
cd go && go test ./tests/feature -run 'API|Api'

# PHP
cd php && ./vendor/bin/sail artisan migrate && ./vendor/bin/sail artisan test --filter=Api
```

手で（Go は `laravel dev`。8000 が埋まっていれば `go/.env` に `SERVER_PORT=8010`。PHP は Sail の `APP_PORT` のポート）:

```sh
TOKEN=$(curl -s -X POST http://localhost:8010/api/tokens \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"email":"test@example.com","password":"password","device_name":"curl"}' | jq -r .token)

curl -s http://localhost:8010/api/projects -H "Authorization: Bearer $TOKEN" -H 'Accept: application/json'

# 終わったらトークンを消す
curl -s -X DELETE http://localhost:8010/api/tokens/current -H "Authorization: Bearer $TOKEN" -H 'Accept: application/json'
```

## 読むファイル

- Go: [`routes/api.go`](../go/routes/api.go)、[`handlers/api/api.go`](../go/handlers/api/api.go)、[`handlers/api/tokens/tokens.go`](../go/handlers/api/tokens/tokens.go)、[`handlers/api/projects/projects.go`](../go/handlers/api/projects/projects.go)、[`handlers/api/tasks/tasks.go`](../go/handlers/api/tasks/tasks.go)、[`actions/apitokens.go`](../go/actions/apitokens.go)、[`actions/tasks.go`](../go/actions/tasks.go)、[`models/api_token.go`](../go/models/api_token.go)、[`database/migrations/2026_12_08_000008_create_api_tokens_table.go`](../go/database/migrations/2026_12_08_000008_create_api_tokens_table.go)、[`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go)（`NewTask.Task` / `TaskChanges.Values`）、[`tests/feature/api_test.go`](../go/tests/feature/api_test.go)
- PHP: [`routes/api.php`](../php/routes/api.php)、[`app/Http/Controllers/Api/`](../php/app/Http/Controllers/Api/)、[`app/Http/Requests/Api/`](../php/app/Http/Requests/Api/)、[`app/Http/Resources/`](../php/app/Http/Resources/)、[`app/Models/User.php`](../php/app/Models/User.php)（`HasApiTokens`）、[`app/Providers/AppServiceProvider.php`](../php/app/Providers/AppServiceProvider.php)（`RateLimiter::for('api')`）、[`config/sanctum.php`](../php/config/sanctum.php)、[`database/migrations/2026_12_07_184511_create_personal_access_tokens_table.php`](../php/database/migrations/2026_12_07_184511_create_personal_access_tokens_table.php)、[`tests/Feature/ApiTest.php`](../php/tests/Feature/ApiTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `authentication.md#stateless-authentication`、`authentication.md#testing`、`routing.md#the-default-route-files`、`rate-limiting.md#how-requests-are-counted`、`pagination.md#converting-results-to-json`、`errors.md`、`validation.md`（`Sometimes`）、`strings.md#random-strings-and-identifiers`、`testing.md#testing-json-apis`
