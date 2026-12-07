# 早見表: Laravel（PHP）↔ Laravel Go

「PHP ならこう書くもの」を Laravel Go で何と書くかの引き表。どれもこのリポジトリで実際に使ったもので、右端の章に説明と両方のコードへのリンクがある。Go の API は `go.laravel.com` v0.2.0 のもの（同梱ドキュメントの場所は [docs/README.md](README.md#laravel-go-の同梱ドキュメント)）。

- PHP のコマンドはこのリポジトリでは `./vendor/bin/sail artisan ...`（下の表では `artisan ...` と略す）
- Go のコマンドは `laravel ...`（Laravel CLI）か、CLI が無ければ `go run . ...`。本番はビルドしたバイナリで `./app ...`
- 「無い」は v0.2.0 で見当たらなかったもの。このリポジトリでどうしたかを書いてある

## ディレクトリ

| やること | Laravel（`php/`） | Laravel Go（`go/`） | 章 |
| --- | --- | --- | --- |
| アプリの組み立て | `bootstrap/app.php` | `bootstrap/app.go` の `Options()` | [00](00-overview.md#ディレクトリの対応表) |
| 設定 | `config/*.php` + `.env` | `.env` だけ（必要なら `Options.Configure`） | [00](00-overview.md#ディレクトリの対応表) |
| ルート | `routes/web.php`、`api.php`、`channels.php`、`console.php` | `routes/web.go`、`api.go`、`channels.go`（スケジュールは `commands/schedule.go`） | [00](00-overview.md#ディレクトリの対応表)、[09](09-json-api.md)、[10](10-broadcasting.md) |
| コントローラー / ハンドラー | `app/Http/Controllers/ProjectController.php` | `handlers/projects/projects.go`（リソースごとに 1 パッケージ） | [03](03-crud-and-policy.md#コントローラー--ハンドラー) |
| 7 つの動詞に入らない操作 | コントローラーにメソッドを足すことも多い | 別のリソースのパッケージ（`handlers/projectmembers`、`handlers/tasktags`） | [03](03-crud-and-policy.md#コントローラー--ハンドラー)、[05](05-relations-and-n-plus-1.md#多対多の付け外しsync) |
| Form Request | `app/Http/Requests/` | ハンドラーと同じファイルの入力構造体（`ProjectInput`、`NewTask`） | [03](03-crud-and-policy.md#form-request--型付きバリデーション) |
| Policy | `app/Policies/ProjectPolicy.php` | モデルのファイル（`models/project.go` の `UpdateProject` など） | [03](03-crud-and-policy.md#policy) |
| 何度も使う複数手順の処理 | コントローラーかモデルのイベント（このリポジトリ） | `actions/`（`CreateTask`、`UpdateTask`、`DeleteProject`、`AttachFile`） | [04](04-tasks.md#メンバーを外したときの担当者)、[08](08-storage.md#消す-action-で明示的に)、[09](09-json-api.md#認可と検証-画面の入力型をそのまま使う) |
| モデル / enum | `app/Models/`、`app/Enums/` | `models/`（enum は名前付きの型と定数） | [01](01-models.md#モデル)、[01](01-models.md#enumステータス優先度役割) |
| マイグレーション | `database/migrations/*.php`（置けば実行） | `database/migrations/*.go`（`migrations.All` に並べる） | [01](01-models.md#マイグレーション) |
| ファクトリー / シーダー | `database/factories/`、`database/seeders/` | 同じ名前のディレクトリ（`factories.Task`、`seeders.All`） | [01](01-models.md#ファクトリーとシーダー) |
| イベント / リスナー | `app/Events/`、`app/Listeners/`（自動検出） | `events/`、`listeners/`（`listeners.All` に並べる） | [06](06-events-queues-mail.md#イベントリスナーキューメール通知の比較) |
| ジョブ | `app/Jobs/` | `jobs/`（`jobs.All`）。queued listener のジョブは `listeners/` に置き、`jobs.All` には書かない | [06](06-events-queues-mail.md#キューに積むリスナーqueued-listener)、[11](11-workflows-vs-batches.md) |
| 通知 / メール | `app/Notifications/` + `resources/views/mail/*.blade.php` | `mails/` の Mailable + `resources/views/mails/*.html` | [06](06-events-queues-mail.md#メールmailable)、[07](07-scheduler-and-commands.md) |
| コンソールコマンド | `app/Console/Commands/`（自動で登録） | `commands/`（`commands.All` に並べる） | [07](07-scheduler-and-commands.md#コマンド-1) |
| API の出力の形 | `app/Http/Resources/` | `handlers/api/api.go` の構造体 | [09](09-json-api.md#レスポンスの形-構造体と-json-タグ) |
| 複数段階の処理 | ジョブを `Bus::batch` で組む（`app/Jobs/`） | `workflows/`（`workflows.All` に並べる） | [11](11-workflows-vs-batches.md#始め方と登録) |
| 自前のサービス | サービスプロバイダ（`app/Providers/`）とコンテナ | `services/services.go` の `Services`（このリポジトリでは空のまま） | [00](00-overview.md#laravel-go-ではこう)、[differences](differences.md#サービスコンテナが無い) |
| Inertia のページ | `resources/js/pages/projects/show.tsx`（小文字） | `resources/js/pages/projects/Show.tsx`（大文字） | [03](03-crud-and-policy.md#画面inertia--react) |
| テスト | `tests/Feature/*Test.php`（Pest） | `tests/feature/*_test.go`（`tests.New(t)`） | [00](00-overview.md#ディレクトリの対応表) |

## コマンド（`artisan` ↔ `laravel`）

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 開発中に全部動かす | `sail up -d` + `sail npm run dev` + `artisan queue:work` | `laravel dev`（サーバー・キューワーカー・Vite。コードを変えると作り直す） | [README](../README.md#動かし方)、[06](06-events-queues-mail.md#ワーカーの起動) |
| マイグレーション | `artisan migrate` | `laravel migrate` | [01](01-models.md#マイグレーション) |
| 作り直してシード | `artisan migrate:fresh --seed` | `laravel migrate:fresh` → `laravel db:seed` | [01](01-models.md#確かめ方) |
| 1 つ戻す | `artisan migrate:rollback` | 無い（`down` が無い。新しいマイグレーションを書く） | [01](01-models.md#違いと理由) |
| ルートの一覧 | `artisan route:list` | `laravel route:list` | [03](03-crud-and-policy.md#違いと理由) |
| 雛形を作る | `make:model -mfs`、`make:controller --resource`、`make:request`、`make:policy`、`make:event`、`make:listener`、`make:notification`、`make:resource`、`make:enum`、`make:job --batched`、`make:command` など | `make:command`、`make:job`、`make:migration` だけ（それぞれ `All` にも足す）。ほかは手で書く | [01](01-models.md)、[03](03-crud-and-policy.md)、[07](07-scheduler-and-commands.md#コマンド-1) |
| API・ブロードキャストを入れる | `artisan install:api`、`artisan install:broadcasting --reverb` | 雛形に `routes/api.go`・`routes/channels.go`・Reverb が最初からある | [09](09-json-api.md#sanctum-を入れる-installapi)、[10](10-broadcasting.md#最初から入っている) |
| その場で試す | `artisan tinker` | 無い。テストか、自分のコマンドで | [01](01-models.md#確かめ方) |
| キューのワーカー | `artisan queue:work` | `laravel queue:work` | [06](06-events-queues-mail.md#ワーカーの起動) |
| 失敗したジョブを戻す | `artisan queue:retry <id>`、`queue:retry-batch <id>` | `queue:retry` / `queue:retry-batch` もある。Workflow の run は `laravel workflow:retry <id>` | [11](11-workflows-vs-batches.md#失敗したジョブの扱い)、[11](11-workflows-vs-batches.md#失敗したときの振る舞い) |
| 進み具合を見る | `job_batches` の行、Horizon | `laravel workflow:list` / `workflow:show <id>` | [11](11-workflows-vs-batches.md#違いと理由) |
| スケジュール | `artisan schedule:list` / `schedule:work` / `schedule:run` | `laravel schedule:list`（`--json`）/ `schedule:work` / `schedule:run` | [07](07-scheduler-and-commands.md#本番での動かし方) |
| WebSocket サーバー | `artisan reverb:start`（このリポジトリでは compose の `reverb` サービス） | `laravel reverb:start`（ローカル開発用） | [10](10-broadcasting.md#動かし方) |
| テスト | `artisan test --filter=Task` | `go test ./tests/feature -run Task` | [README](../README.md#動かし方) |
| 整形・静的検査 | `sail bin pint`、`sail composer types:check`（Larastan） | `gofmt -w .`、`go vet ./...` | [README](../README.md#動かし方) |

## ルーティング

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 7 つのルート | `Route::resource('projects', ProjectController::class)` | `route.Resource("projects", routing.Resource{Index: projects.Index, ...})` | [03](03-crud-and-policy.md#ルーティング-resource-ルート) |
| 一部だけ | `->only(['store', 'destroy'])` | `routing.Resource` のフィールドを書かない | [03](03-crud-and-policy.md#ルーティング-resource-ルート) |
| 入れ子 | `Route::resource('projects.tasks', ...)->scoped()` | `route.Prefix("/projects/{project}").Name("projects.").Resource("tasks", ...)` | [04](04-tasks.md#入れ子のルートとスコープ付きバインディング) |
| ID の無いリソース | `Route::singleton('projects.tasks.tags', ...)` | `.Singleton("tags", routing.Singleton{Update: ...})` | [05](05-relations-and-n-plus-1.md#多対多の付け外しsync) |
| ログイン必須 | `Route::middleware(['auth', 'verified'])->group(...)` | `route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(...)` | [02](02-auth.md#ログイン必須のルート) |
| ゲストだけ | `guest` | `auth.RedirectIfAuthenticated{}` | [02](02-auth.md#仕組み-セッションガードミドルウェア) |
| 回数制限 | `throttle:6,1`、`RateLimiter::for('api', ...)` + `throttle:api` | `middleware.ThrottlePerMinute(6).WithBucket("...")`（名前付きのリミッターは無い） | [02](02-auth.md#メール確認)、[09](09-json-api.md#ルートとレート制限-1) |
| ルートモデルバインディング | 引数に `Project $project` | `model.FromRoute[models.Project](r, "project")` | [03](03-crud-and-policy.md#ルートモデルバインディング) |
| 親の中から子を探す | `->scoped()` | `model.Related[models.Task](&project, "tasks").FromRoute(r, "task")` | [04](04-tasks.md#入れ子のルートとスコープ付きバインディング) |
| URL を作る（フロント） | Wayfinder（`ProjectController.update.form(project)`） | 無い。文字列で書く（`` `/projects/${project.id}` ``） | [03](03-crud-and-policy.md#画面inertia--react) |

## リクエストとバリデーション

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 本文を検証して受け取る | Form Request の `rules()` → `$request->validated()` | 入力構造体の `Rules()` → `form, err := r.Validate[ProjectInput]()` | [03](03-crud-and-policy.md#form-request--型付きバリデーション) |
| 規則 | `'required'`、`'max:255'`、`'email'` | `rule.Required`、`rule.Max(255)`、`rule.Email` | [02](02-auth.md#登録)、[03](03-crud-and-policy.md#form-request--型付きバリデーション) |
| NULL を許す | `'nullable'` | ポインター型（`*string`） | [03](03-crud-and-policy.md#form-request--型付きバリデーション) |
| enum の値だけ | `Rule::enum(TaskStatus::class)` | `rule.In(models.StatusTodo, ...)` | [04](04-tasks.md#作成更新のバリデーション) |
| DB にあるか | `Rule::exists('project_user', 'user_id')->where(...)` | `rule.Exists("project_user", "user_id").Where(...)`（モデルがあれば `model.Exists`） | [04](04-tasks.md#作成更新のバリデーション) |
| 一意か | `Rule::unique(User::class)` | `model.Unique[models.User]()` | [02](02-auth.md#登録) |
| 最初の失敗で止める | `'bail'` | `rule.Bail`（列の先頭） | [03](03-crud-and-policy.md#form-request--型付きバリデーション) |
| 配列の要素 | `'tag_ids.*' => [...]` | `rule.Each(...)` | [05](05-relations-and-n-plus-1.md#検証にも-n1-がある) |
| 送られたときだけ | `'sometimes'` | `validation.Sometimes[T]` | [04](04-tasks.md#部分更新のバリデーション) |
| ルートで変わる規則 | `$this->route('project')` を規則の中で | `Rules(r *web.Request) (validation.Rules, error)` | [04](04-tasks.md#作成更新のバリデーション) |
| 入力の変換 | `prepareForValidation` など | `transform:"lowercase"` タグ | [02](02-auth.md#登録) |
| クエリ文字列 | `$request->enum()` / `integer()` / `boolean()` | `r.QueryInto(&filters)` / `r.Query[T]()`（合わない値はゼロ値） | [04](04-tasks.md#クエリの組み立て一覧の絞り込み並べ替え) |
| アップロード | `$request->file('file')`、`'file'`、`'mimes:pdf'`、`'max:10240'` | 入力構造体の `*web.Upload`、`rule.Mimes("pdf")`、`rule.Max(10*1024)` | [08](08-storage.md#検証-webupload-と-rulemimes--rulemax) |
| 検証の後でエラーにする | `ValidationException::withMessages([...])`、クロージャの規則 | `return web.Invalid("email", "...")` | [03](03-crud-and-policy.md#form-request--型付きバリデーション)、[09](09-json-api.md#トークン認証-用意されているのはリクエストガードまで) |
| 認可してから検証 | Form Request の `authorize()`（必ず先に呼ばれる） | ハンドラーで `auth.Authorize` してから `r.Validate` | [03](03-crud-and-policy.md#違いと理由-2) |

## 認証と認可

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 今のユーザー | `$request->user()`、`auth()->user()` | `models.CurrentUser(r)`、`r.User[models.User]()`。下の層では `models.CurrentUser(ctx)` | [02](02-auth.md#現在のユーザーの取り方) |
| ログイン | `Auth::attempt($credentials, $remember)` | `auth.Attempt(r, email, password, remember)` | [02](02-auth.md#ログインとログアウト) |
| ログインさせずに照合 | `Hash::check(...)` | `auth.Validate[models.User](r, email, password)` | [09](09-json-api.md#トークン認証-用意されているのはリクエストガードまで) |
| 元のページへ戻す | `redirect()->intended()` | `auth.RedirectIntendedRoute("dashboard")` | [02](02-auth.md#ログイン必須のルート) |
| パスワードのハッシュ | モデルの `'hashed'` キャスト | `hash.Make(r, password)` | [02](02-auth.md#登録) |
| ログインの回数制限 | `RateLimiter::for('login', ...)`（Fortify） | `rate.Check` / `rate.Hit` / `rate.Clear` | [02](02-auth.md#ログインとログアウト) |
| トークン認証 | Sanctum（`auth:sanctum`、`createToken()`） | `auth.Via(guard)` + 自前の `api_tokens` | [09](09-json-api.md#違いと理由) |
| Policy の 1 つの能力 | `public function update(User $user, Project $project): Response` | `func UpdateProject(project *Project) auth.Ability[User]` | [03](03-crud-and-policy.md#policy) |
| 認可（拒否なら止める） | `Gate::authorize('update', $project)` | `if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil { return web.Fail(err) }` | [03](03-crud-and-policy.md#policy) |
| bool で知りたい | `$user->can(...)`、`Gate::allows(...)` | `auth.Can(r, ...)` | [03](03-crud-and-policy.md#policy)、[09](09-json-api.md#認可と検証-画面の入力型をそのまま使う) |
| 403 / 404 で断る | `Response::deny($m)` / `Response::denyAsNotFound()` | `auth.Deny(m)` / `auth.DenyAsNotFound()` | [03](03-crud-and-policy.md#違いと理由-3) |
| チャンネルの認可 | `Broadcast::channel('projects.{project}', fn (User $user, Project $project) => ...)` | `channel.Private("projects.{project}", func(r, user) (bool, error))` | [10](10-broadcasting.md#違いと理由) |

## レスポンス

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| Inertia のページ | `Inertia::render('projects/show', [...])` | `inertia.Render("projects/Show", inertia.Props{...})` | [03](03-crud-and-policy.md#画面inertia--react) |
| 全ページに渡す | `HandleInertiaRequests::share()` | `bootstrap/app.go` の `share` | [02](02-auth.md#現在のユーザーの取り方) |
| フラッシュ | `Inertia::flash('toast', [...])` | `inertia.Flash(r, "status", "...")` | [03](03-crud-and-policy.md#コントローラー--ハンドラー) |
| ルート名でリダイレクト | `to_route('projects.show', $project)` | `web.RedirectRoute("projects.show", "project", &project)` | [03](03-crud-and-policy.md#コントローラー--ハンドラー) |
| 失敗を返す | 例外を投げる（`firstOrFail`、`abort(403)`） | `return web.Fail(err)`（エラーの種類でステータスが決まる） | [03](03-crud-and-policy.md#違いと理由-1)、[09](09-json-api.md#エラーの返し方-1) |
| JSON | `JsonResource::toArray`、`whenLoaded` | 出す項目の構造体 + `web.JSON(...)` | [09](09-json-api.md#レスポンスの形-構造体と-json-タグ) |
| 201 / 204 | 作ったばかりのモデルなら Resource が 201、`response()->noContent()` | `web.Created(...)`、`web.NoContent()` | [09](09-json-api.md#違いと理由) |
| ファイルを返す | `Storage::download($path, $name)` | `web.DiskDownload(storage.From(r), path, name)` | [08](08-storage.md#ダウンロード-webdiskdownload) |
| レスポンスの後で動かす | `dispatch(...)->afterResponse()` | `r.Background(fn)`（キューを通らない。試し直さない） | [11](11-workflows-vs-batches.md#rbackground-は今回使わない) |

## モデルとクエリ

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 1 件 | `Task::find($id)` | `model.Find[models.Task](ctx, id)` | [01](01-models.md#eloquent-はリレーションを読むと裏でクエリが走るlaravel-go-は走らない) |
| クエリ | `Task::query()->where('status', '!=', ...)` | `model.Query[models.Task]().WhereNe("status", ...)` | [01](01-models.md#スコープよく使う絞り込み)、[07](07-scheduler-and-commands.md#コマンド-1) |
| リレーションからたどる | `$project->tasks()` | `model.Related[models.Task](&project, "tasks")` | [01](01-models.md#ソフトデリート)、[04](04-tasks.md#入れ子のルートとスコープ付きバインディング) |
| 作る / 更新 / 消す | `Task::create([...])` / `$task->update([...])` / `$task->delete()` | `model.Create(ctx, &task)` / `model.Update(ctx, &task, db.Values{...})` / `model.Delete(ctx, &task)` | [01](01-models.md)、[04](04-tasks.md#部分更新のバリデーション) |
| 一括代入の保護 | `#[Fillable([...])]` | 無い。入力構造体から必要なフィールドだけ写す | [01](01-models.md#違いと理由-1) |
| トランザクション | `DB::transaction(fn () => ...)` | `db.Transaction(ctx, func(ctx) error {...})`（中では渡された `ctx` を使う） | [03](03-crud-and-policy.md#コントローラー--ハンドラー) |
| 条件つきで足す | `->when($value, fn ($q, $v) => ...)` | `.When(cond, func(q) *model.Builder[T] {...})` | [04](04-tasks.md#クエリの組み立て一覧の絞り込み並べ替え) |
| ローカルスコープ | `#[Scope] protected function overdue(Builder $query)` → `->overdue()` | `func OverdueTasks(q *model.Builder[Task]) *model.Builder[Task]` → `.Scope(models.OverdueTasks)` | [01](01-models.md#スコープよく使う絞り込み) |
| ソフトデリート | `SoftDeletes`（グローバルスコープで自動で除く） | 無い。自前の `TrashTask` と `UntrashedTasks`、リレーションに `scope=Untrashed` | [01](01-models.md#ソフトデリート) |
| ページ分け | `->paginate(15)->withQueryString()` | `.Paginate(r, r.Page(15))` → `.WithQueryString()` | [04](04-tasks.md#ページネーション) |
| 列の値だけ | `->pluck('id')` | `.Pluck[int64](ctx, "id")` | [11](11-workflows-vs-batches.md#aggregate-ステップの中) |
| Eager Loading | `->with('assignee')`、`->with(['tags' => fn ($q) => ...])` | `.With("assignee")`、`.WithQuery("tags", fn)` | [05](05-relations-and-n-plus-1.md#一覧の-eager-loading) |
| 件数 | `->withCount('comments')` → `comments_count` | `.WithCount("comments")` → `CommentsCount *int` + `model:"count"`（無いと panic） | [05](05-relations-and-n-plus-1.md#一覧の-eager-loading) |
| 後から読み込む | `$task->load([...])` | `model.Load(r, &task, "assignee")`、`model.LoadQuery(r, &task, "tags", fn)` | [05](05-relations-and-n-plus-1.md#詳細ページ-持っているモデルに後から読み込む) |
| 読み込んでいないリレーション | その場でクエリ（遅延読み込み） | 空のまま（belongs_to は nil） | [05](05-relations-and-n-plus-1.md#遅延読み込みeloquentと読まないと空laravel-go) |
| 中間テーブル | `attach` / `sync` / `detach`、`withPivot('role')` | `model.AttachWith` / `model.Sync` / `model.Detach`、埋め込み型 + `model:"join"` | [01](01-models.md#リレーション)、[05](05-relations-and-n-plus-1.md#多対多の付け外しsync) |
| 変わったか | `$task->wasChanged('assignee_id')` | 更新前の値を取っておいて比べる（`model.Updated` イベントなら `e.Changed(...)`） | [06](06-events-queues-mail.md#イベントを発行する-1) |
| 保存のたびに値を入れる | モデルイベント `saving` | フック `Creating(ctx)` / `Updating(ctx, values)` | [11](11-workflows-vs-batches.md#完了した日時を持たせたcompleted_at) |
| 消えたら後始末 | モデルイベント `deleted` / `forceDeleting` | フック `Deleting` / イベント `model.Deleted[M]` もあるが、このリポジトリでは action に書いた | [08](08-storage.md#違いと理由) |
| ファクトリー | `Task::factory()->for($project)->overdue()->create()` | `client.Create(factories.Task.For("project", &project).State(factories.Overdue))` | [01](01-models.md#ファクトリーとシーダー) |

## イベント・キュー・メール

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| イベントを出す | `TaskAssigned::dispatchIf($cond, $task)` | `event.Dispatch(ctx, events.TaskAssigned{...})` | [06](06-events-queues-mail.md#イベントを発行する-1) |
| リスナーを登録 | 自動検出（`handle` の引数の型） | `listeners.All` に `laravel.Listen(fn)` / `laravel.ListenQueued(fn)` | [06](06-events-queues-mail.md#キューに積むリスナーqueued-listener) |
| キューに積むジョブ | `implements ShouldQueue`、`handle()` | `Handle(ctx) error` を持つ構造体 | [06](06-events-queues-mail.md#イベントリスナーキューメール通知の比較) |
| モデルを持たせる | `SerializesModels`（ID だけ積んで読み直す） | フィールドに `queue:"model"` | [06](06-events-queues-mail.md#キューに積むリスナーqueued-listener) |
| 試し直し | `#[Tries(3)]`、`#[Backoff(10, 60)]` | `JobOptions()` の `queue.Options{Tries, Backoff}` | [06](06-events-queues-mail.md#イベントリスナーキューメール通知の比較) |
| 行が消えていたら | `#[DeleteWhenMissingModels]` で捨てる（既定は失敗） | 既定で捨てる（`FailWhenMissingModels` で失敗） | [06](06-events-queues-mail.md#イベントリスナーキューメール通知の比較) |
| 途中でやめる | Notification の `shouldSend()` が `false` | `return queue.Delete()` | [06](06-events-queues-mail.md#キューに積むリスナーqueued-listener) |
| メールを送る | `$user->notify(new TaskAssigned($task))` | `mail.To(user).Send(ctx, mails.TaskAssigned{...})` | [06](06-events-queues-mail.md#メールmailable) |
| メールをキューに | Notification に `ShouldQueue` | `mail.To(user).Queue(ctx, m)`（積む時点で描画する） | [07](07-scheduler-and-commands.md#メールの中身がいつの状態か) |
| メールの本文 | Blade（`MailMessage`、Markdown メール） | `html/template`（`{{template "mail::layout" .}}`） | [06](06-events-queues-mail.md#メールmailable) |
| 開発中のメール | Mailpit（SMTP） | `log` メーラー（SMTP のメーラーが無い） | [06](06-events-queues-mail.md#キューとメールの設定-1) |

## コマンドとスケジュール

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| コマンドの名前 | `#[Signature('tasks:remind-due')]` | `func (*RemindDueTasks) Name() string` | [07](07-scheduler-and-commands.md#違いと理由) |
| 本体 / 戻り値 | `handle(): int`、`self::SUCCESS` | `Run(ctx, c *console.Console) error` | [07](07-scheduler-and-commands.md#違いと理由) |
| 出力 | `$this->info(...)` | `c.Successf(...)`（標準エラー）、`c.Line(...)`（標準出力） | [07](07-scheduler-and-commands.md#コマンド-1) |
| 今の時刻 | `now()` | `date.Now(ctx)`（`time.Now()` はテストで進められない） | [07](07-scheduler-and-commands.md#コマンド-1) |
| 毎日 / 毎週 | `Schedule::command('x')->dailyAt('08:00')`、`->weeklyOn(1, '08:00')` | `s.Command("x").DailyAt("08:00")`、`.WeeklyOn(time.Monday, "08:00")` | [07](07-scheduler-and-commands.md#スケジュール-1)、[11](11-workflows-vs-batches.md) |
| 1 台だけで | `->onOneServer()` | `.OnOneRunner()` | [07](07-scheduler-and-commands.md#違いと理由) |
| タイムゾーン | `->timezone('Asia/Tokyo')` | 無い（UTC だけ。時刻をずらすか `When` で確かめる） | [07](07-scheduler-and-commands.md#違いと理由) |

## ストレージとブロードキャスト

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 既定のディスク | `Storage::`、`Storage::disk('s3')` | `storage.From(ctx)`、`storage.Use("s3")` | [08](08-storage.md#保存-uploadstore-と-action) |
| 保存 | `$file->store('attachments')` | `upload.Store(ctx, storage.From(ctx), "attachments")` | [08](08-storage.md#違いと理由) |
| 署名付き URL | `Storage::temporaryUrl(...)` | `storage.TemporaryURL(r, path, 5*time.Minute)` | [08](08-storage.md#s3-に切り替えるとき) |
| ブロードキャストするイベント | `implements ShouldBroadcast`、`broadcastOn()`、`broadcastWith()` | `BroadcastOn()` を持つ構造体（ペイロードは `json` タグ） | [10](10-broadcasting.md#違いと理由) |
| 本人のタブを外す | `broadcast($event)->toOthers()` | `event.Dispatch(broadcast.ToOthers(ctx), ev)` | [10](10-broadcasting.md#発行する-actionsupdatetask-の中で) |
| live props | `Inertia::live($value, Event::class, $channel)` | `inertia.Live(value, events.TaskStatusChanged{ProjectID: ...})` | [10](10-broadcasting.md#画面-inertia-の-live-props-1) |

## 複数段階の処理と並行

| やること | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 並行に動かして全部終わったら次 | `Bus::batch([...])->then(...)` | Workflow の `run.Step` の中で `task.Map`（大きければ `queue.NewBatch` + `Resume`） | [11](11-workflows-vs-batches.md#違いと理由) |
| 順番に | `Bus::chain([...])` | Workflow の `Handle` に `run.Step` / `run.Do` を順に書く | [11](11-workflows-vs-batches.md#workflowdurable-な処理) |
| 段階の間の値 | 自分のテーブル（`weekly_reports`）に保存 | ステップの戻り値をフレームワークが保存 | [11](11-workflows-vs-batches.md#段階の間の値は-db-に置く) |
| 二重に始めない | 自分で作る | `workflow.StartOnce(ctx, key, w)` | [11](11-workflows-vs-batches.md#始め方と登録) |
| 1 つの処理の中で並行 | できない（ジョブに分けてワーカーを増やす） | `task.Run` / `task.Map` | [11](11-workflows-vs-batches.md#php-との考え方の違い) |

## テスト

| やること | Laravel（PHP、Pest） | Laravel Go | 章 |
| --- | --- | --- | --- |
| ログイン済みで | `$this->actingAs($user)->get(...)` | `client.ActingAs(&user).Get(...)` | [02](02-auth.md#ログイン済みでリクエストする) |
| データを作る | `User::factory()->create()` | `client.Create(factories.User)` | [02](02-auth.md#ログイン済みでリクエストする) |
| ステータス | `->assertForbidden()` / `assertNotFound()` | `.AssertForbidden()` / `.AssertNotFound()` | [03](03-crud-and-policy.md#書き方の対応) |
| 検証エラー | `->assertSessionHasErrors('name')` | `.AssertInvalid("name")`、`.AssertRedirectBackWithErrors("name")` | [02](02-auth.md#ログイン済みでリクエストする)、[03](03-crud-and-policy.md#書き方の対応) |
| Inertia の props | `->assertInertia(fn (Assert $page) => ...)` | `.AssertInertia("x").AssertProp(...)`、`AssertInertiaMatches` | [03](03-crud-and-policy.md#書き方の対応)、[04](04-tasks.md#書き方の対応) |
| DB | `$this->assertDatabaseHas(...)` | `client.AssertDatabaseHas(...)` | [03](03-crud-and-policy.md#書き方の対応) |
| JSON API | `$this->withToken($t)->getJson(...)`、`assertJson(fn (AssertableJson $json) => ...)` | `client.WithToken(t).GetJSON(...)`、`AssertJSONMatches(...)` | [09](09-json-api.md#テスト) |
| キュー | `Queue::fake()` | `queuetest.New(client)` | [06](06-events-queues-mail.md#テスト) |
| メール | `Notification::fake()`、array メーラー | `mailtest.New(client)`（`AssertSent` / `AssertQueued`） | [06](06-events-queues-mail.md#テスト)、[07](07-scheduler-and-commands.md#テスト) |
| ブロードキャスト | `Event::fake([...])` | `broadcasttest.New(client)` | [10](10-broadcasting.md#テスト) |
| ディスク | `Storage::fake()` | `tests.New(t, laraveltest.FakeDisk())` | [08](08-storage.md#テスト) |
| バッチ / Workflow | `Bus::fake()` → `Bus::assertBatched(...)` | `workflowtest.New(client)` / `workflowtest.Start(client, w)` | [11](11-workflows-vs-batches.md#テスト) |
| 時計 | `$this->travelTo(...)`、`$this->travel(1)->day()` | `client.TravelTo(...)`、`client.Travel(24 * time.Hour)` | [07](07-scheduler-and-commands.md#テスト) |
| コマンド | `$this->artisan('x')->assertSuccessful()` | `client.Command("x").AssertSuccessful()` | [07](07-scheduler-and-commands.md#テスト) |
| クエリ数 | `DB::enableQueryLog()` + `count(DB::getQueryLog())` | `laraveltest.OptionFunc` で `QueryListener` を差し込む | [05](05-relations-and-n-plus-1.md#テスト-クエリ数が件数に比例しないこと) |
| 環境変数を変える | `config([...])`、`phpunit.xml` | `tests.New(t, laraveltest.Env(...))`、`tests/tests.go` | [10](10-broadcasting.md#テスト) |
