# 03. プロジェクトの CRUD とメンバー管理: resource ルート・Policy・バリデーション

## やりたいこと

- プロジェクトの一覧・作成・表示・編集・削除と、メンバーの追加・削除を作る
- 一覧には自分が所属するプロジェクトだけを出す
- 作った人が owner。owner だけが編集・削除・メンバー管理をできる。member は見るだけ
- メンバーはメールアドレスで追加する
- 所属していない人には、プロジェクトがあるかどうかも分からないようにする（403 ではなく 404）

| URL | 何をする | ルート名 | 誰が通れるか |
| --- | --- | --- | --- |
| `GET /projects` | 一覧 | `projects.index` | ログイン済みかつメール確認済み（以下同じ） |
| `GET /projects/create`、`POST /projects` | 作成フォーム・作成 | `projects.create`、`projects.store` | 誰でも |
| `GET /projects/{project}` | 表示（メンバー一覧つき） | `projects.show` | メンバー |
| `GET /projects/{project}/edit`、`PUT /projects/{project}` | 編集フォーム・更新 | `projects.edit`、`projects.update` | owner |
| `DELETE /projects/{project}` | 削除 | `projects.destroy` | owner |
| `POST /projects/{project}/members` | メンバーを追加 | `projects.members.store` | owner |
| `DELETE /projects/{project}/members/{member}` | メンバーを外す | `projects.members.destroy` | owner（owner 自身は外せない） |

メンバーでない人はどれも 404、member が owner 専用の操作をすると 403。URL とルート名は両方でそろえてある。

## ルーティング: resource ルート

### Laravel（PHP）ではこう

[`routes/web.php`](../php/routes/web.php):

```php
Route::middleware(['auth', 'verified'])->group(function () {
    Route::resource('projects', ProjectController::class);
    Route::resource('projects.members', ProjectMemberController::class)
        ->only(['store', 'destroy'])
        ->scoped();
});
```

- `Route::resource` が 7 つのルート（index / create / store / show / edit / update / destroy）を一度に登録する。どのメソッドを呼ぶかはコントローラーのメソッド名で決まる
- `projects.members` のようにドットでつなぐと入れ子のリソースになり、`/projects/{project}/members/{member}` ができる。`only` で使うアクションだけに絞る
- `scoped()` は「子（`{member}`）を親（`{project}`）のリレーション経由で探す」指定。下の[ルートモデルバインディング](#ルートモデルバインディング)を参照

### Laravel Go ではこう

[`routes/web.go`](../go/routes/web.go):

```go
route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
	route.Resource("projects", routing.Resource{
		Index:   projects.Index,
		Create:  projects.Create,
		Store:   projects.Store,
		Show:    projects.Show,
		Edit:    projects.Edit,
		Update:  projects.Update,
		Destroy: projects.Destroy,
	})
	route.Prefix("/projects/{project}").Name("projects.").Resource("members", routing.Resource{
		Store:   projectmembers.Store,
		Destroy: projectmembers.Destroy,
	})
})
```

- `route.Resource` に `routing.Resource` 構造体でハンドラー関数を渡す。渡したフィールドのぶんだけルートができる（PHP の `only` にあたるのは「フィールドを書かない」）
- 入れ子は専用の書き方が無く、`Prefix` と `Name` のグループの上に `Resource` を登録する（`routing.md#nested-resources`）。パラメーター名は単数形（`members` → `{member}`）

### 違いと理由

- PHP はコントローラーのクラス名を文字列で渡し、メソッド名の規約で結び付く。Go は関数値を構造体のフィールドに入れるので、打ち間違いや未実装はコンパイルで分かる
- この章の時点では、`go run . route:list` と `sail artisan route:list --path=projects` で両方とも同じ 9 本のルートが出た（後の章でタスクなどのルートが増える）

## コントローラー ↔ ハンドラー

### Laravel（PHP）ではこう

`sail artisan make:controller ProjectController --resource --model=Project --requests` で、7 つのメソッドと Form Request 2 つ（`StoreProjectRequest`、`UpdateProjectRequest`）が雛形として作られる。メンバー管理は別のコントローラー [`ProjectMemberController`](../php/app/Http/Controllers/ProjectMemberController.php)。

[`app/Http/Controllers/ProjectController.php`](../php/app/Http/Controllers/ProjectController.php) の抜粋:

```php
public function store(StoreProjectRequest $request): RedirectResponse
{
    $user = $request->user();

    $project = DB::transaction(function () use ($request, $user) {
        $project = Project::create([...$request->validated(), 'owner_id' => $user->id]);
        $project->members()->attach($user, ['role' => ProjectRole::Owner]);

        return $project;
    });

    Inertia::flash('toast', ['type' => 'success', 'message' => __('Project created.')]);

    return to_route('projects.show', $project);
}
```

メソッドの引数に型を書くと、サービスコンテナが中身を用意して渡す（`StoreProjectRequest` は検証済みの入力、`Project $project` は URL の ID から引いたモデル）。

### Laravel Go ではこう

リソースごとにパッケージを 1 つ作り、`Index` などの関数を並べる（[`handlers/projects/projects.go`](../go/handlers/projects/projects.go)）。メンバー管理は「projects に `AddMember` のような独自の動詞を足さず、別のパッケージにする」のが AGENTS.md の方針なので [`handlers/projectmembers/`](../go/handlers/projectmembers/projectmembers.go)。

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProjectInput]()
	if err != nil {
		return web.Fail(err)
	}

	project := models.Project{Name: form.Name, Description: form.Description}
	if err := actions.CreateProject(r, models.CurrentUser(r), &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Project created.")

	return web.RedirectRoute("projects.show", "project", &project)
}
```

作成とオーナーの登録は 1 つのトランザクションにしたいので、[`actions/projects.go`](../go/actions/projects.go) の `CreateProject` に出した。`db.Transaction` のコールバックに渡る `ctx` を使わないとトランザクションの外で走る（`models.md` の注意）。

### 違いと理由

- PHP は「引数に書けば入ってくる」。Go は何も注入されず、ハンドラーが `r` から順に取り出す（入力 → 認可 → 処理 → レスポンス）。手順が全部見えるぶん行数は増える
- エラーは PHP では例外（`firstOrFail` の 404、`authorize` の 403）が飛んでフレームワークが受け止める。Go は関数が `error` を返し、ハンドラーが `web.Fail(err)` に渡すとそのエラーに合ったステータスになる
- フラッシュメッセージは、PHP はスターターキットのトースト（`Inertia::flash('toast', [...])`）、Go は雛形の `AppLayout` が表示する `status`（`inertia.Flash(r, "status", ...)`）に合わせた

## Form Request ↔ 型付きバリデーション

### Laravel（PHP）ではこう

入力の検証は Form Request クラスに書く（`make:request`）。`authorize()` と `rules()` の 2 つのメソッドを持ち、コントローラーの引数に書くだけで、メソッドに入る前に「認可 → 検証」が走る。

[`app/Http/Requests/UpdateProjectRequest.php`](../php/app/Http/Requests/UpdateProjectRequest.php):

```php
public function authorize(): Response
{
    return Gate::inspect('update', $this->route('project'));
}

public function rules(): array
{
    return [
        'name' => ['required', 'string', 'max:255'],
        'description' => ['nullable', 'string', 'max:2000'],
    ];
}
```

- `authorize()` が `false` を返すと常に 403 になる。Policy の 404（後述の `denyAsNotFound`）をそのまま返したいので、`bool` ではなく `Gate::inspect` の `Response` を返している
- メンバー追加の [`StoreProjectMemberRequest`](../php/app/Http/Requests/StoreProjectMemberRequest.php) は `exists:users,email` に加えて、「もうメンバー」をクロージャのルールで弾く。`bail` で最初の失敗で止める

### Laravel Go ではこう

入力の形を構造体で書き、`Rules` メソッドで規則を付ける。`r.Validate[T]()` が本文を構造体に読み込んで検証する。

```go
type ProjectInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *ProjectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}
```

- `string` / `nullable` にあたる規則は無い。型（`string`、`*string`）がそのまま規則になる。空の入力はミドルウェアが `null` に変えるので、`*string` が `nil` になる
- 規則は `&f.Name` のようにフィールドのポインターで指すので、フィールド名の打ち間違いはコンパイルエラー
- メンバー追加の `email` は PHP の `bail` と同じく `rule.Bail` を先頭に置き、形式が違えば `model.Exists` の問い合わせをしない
- 規則だけで書けない検査（もうメンバーか）は、検証のあとにハンドラーで調べて `web.Invalid("email", "...")` を返す。失敗した検証と同じく、フォームへ戻ってエラーが出る（`validation.md#adding-errors-after-validation`）

```go
joined, err := model.Related[models.User](&project, "members").WhereEq("id", user.ID).Exists(r)
if err != nil {
	return web.Fail(err)
}

if joined {
	return web.Invalid("email", "That user is already a member of this project.")
}
```

### 違いと理由

- PHP は作成用と更新用で Form Request を 2 つ作る（`make:controller --requests` がそうする）。Go は規則が同じなので `ProjectInput` 1 つを Store と Update で使っている
- Go の型にも `Authorize` メソッドを付けられる（`validation.md#authorizing-the-request`）が、ここでは使わず、ハンドラーで `auth.Authorize` を呼んでから `r.Validate` している。issue の指定（`auth.Authorize` で 403）と、「認可してから検証する」順番が見えるほうが比べやすいため。順番が逆だと、member が空の名前で更新したときに 403 ではなく検証エラーが返ってしまう。PHP の Form Request は `authorize()` を必ず先に呼ぶので、この心配が無い
- メールアドレスは、Go は登録のときに小文字にそろえているので（`transform:"lowercase"`）追加のときも小文字にしてから探す。PHP のスターターキットは登録で小文字にしないので、追加でもそのまま探す

## Policy

### Laravel（PHP）ではこう

`sail artisan make:policy ProjectPolicy --model=Project` で [`app/Policies/ProjectPolicy.php`](../php/app/Policies/ProjectPolicy.php) ができる。`App\Models\Project` に対する `App\Policies\ProjectPolicy` は名前の規約で自動的に見つかるので、登録は要らない。

```php
public function update(User $user, Project $project): Response
{
    return $this->ownerOnly($user, $project, "Only the project's owner can edit it.");
}

private function ownerOnly(User $user, Project $project, string $message): Response
{
    return match ($this->roleIn($project, $user)) {
        null => Response::denyAsNotFound(),
        ProjectRole::Owner => Response::allow(),
        ProjectRole::Member => Response::deny($message),
    };
}

private function roleIn(Project $project, User $user): ?ProjectRole
{
    return $project->members()->whereKey($user->id)->first()?->membership->role;
}
```

使う側は能力の名前を文字列で渡す。

```php
Gate::authorize('view', $project);                     // コントローラーで。拒否なら例外
Gate::authorize('removeMember', [$project, $member]);  // 引数が 2 つ以上なら配列
$user->can('update', $project);                        // bool が欲しいとき（画面のボタンの出し分け）
```

### Laravel Go ではこう

能力ごとに `auth.Ability[models.User]` を返す関数を書く。AGENTS.md の方針（`policies/` パッケージが無ければモデルのファイルに置く）に従って [`models/project.go`](../go/models/project.go) に置いた。

```go
func UpdateProject(project *Project) auth.Ability[User] {
	return ownerOnly(project, "Only the project's owner can edit it.")
}

func ownerOnly(project *Project, message string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := roleIn(ctx, project, user)
		if err != nil {
			return err
		}

		if role != RoleOwner {
			return auth.Deny(message)
		}

		return nil
	}
}

func roleIn(ctx context.Context, project *Project, user *User) (ProjectRole, error) {
	member, err := model.Related[ProjectMember](project, "members").Find(ctx, user.ID)
	if db.IsNotFound(err) {
		return "", auth.DenyAsNotFound()
	}
	if err != nil {
		return "", err
	}

	return member.Join.Role, nil
}
```

使う側は関数を呼んで能力を作り、`auth.Authorize` に渡す。

```go
if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
	return web.Fail(err) // 拒否なら 403、DenyAsNotFound なら 404
}

canUpdate, err := auth.Can(r, models.UpdateProject(&project)) // bool が欲しいとき
```

### 違いと理由

- PHP は能力を文字列（`'update'`）で指し、モデルの型から Policy クラスを探す。Go は能力が普通の関数なので、名前や引数の型の間違いがコンパイルで分かり、登録も探索も無い
- 拒否の種類はそろっている: `Response::deny($message)` ↔ `auth.Deny(message)`（403）、`Response::denyAsNotFound()` ↔ `auth.DenyAsNotFound()`（404）
- 能力が DB を引くのはどちらも同じ。Go の能力は `ctx` を受け取るので、そのまま `model.Related(...).Find(ctx, ...)` できる。DB のエラーは拒否ではなく 500 になる
- owner かどうかは `projects.owner_id` ではなく `project_user.role` で判定している。メンバーかどうかと役割を 1 回の問い合わせで分かり、「所属していなければ 404、member なら 403」を 1 か所で決められるため。作成時に両方に書くので、今はどちらで見ても同じ
- 画面のボタンの出し分けは、両方とも `show` で `can: {update, delete, manageMembers}` を props に入れて渡す。隠したボタンはエンドポイントを守らないので、各アクションでも必ず認可する

## ルートモデルバインディング

### Laravel（PHP）ではこう

コントローラーの引数に `Project $project` と書くと、`{project}` の値で `Project` を探して渡す（暗黙のバインディング）。無ければコントローラーに入る前に 404。

入れ子の `projects.members` に `scoped()` を付けると、`{member}` は `$project->members()` の中から探される。プロジェクトに所属していない人の ID なら 404 で、しかも取り出した `User` には `membership`（ピボット）が付いてくる。

```php
public function destroy(Project $project, User $member): RedirectResponse
```

### Laravel Go ではこう

ハンドラーの中で `model.FromRoute` を呼ぶ。ID が数字でない・行が無いときは `*db.NotFoundError` が返り、`web.Fail` が 404 にする。

```go
project, err := model.FromRoute[models.Project](r, "project")
if err != nil {
	return web.Fail(err)
}

member, err := model.Related[models.ProjectMember](&project, "members").FromRoute(r, "member")
if err != nil {
	return web.Fail(err)
}
```

入れ子は親のリレーションから `FromRoute` する（`models.md#nested-models`）。PHP の `scoped()` と同じく、そのプロジェクトのメンバーでなければ 404。要素の型を `ProjectMember` にしているので、`member.Join.Role` も一緒に読める。

### 違いと理由

- PHP はミドルウェア（`SubstituteBindings`）がコントローラーの前にモデルを引く。Go はハンドラーが明示的に引く。Go のほうが「いつ DB を引くか」と「失敗したらどうなるか」がコードに見える
- 入れ子のスコープは、PHP はルートの `scoped()`、Go はハンドラーで `model.Related(...).FromRoute`

## 画面（Inertia + React）

| ページ | Go | PHP |
| --- | --- | --- |
| 一覧 | [`pages/projects/Index.tsx`](../go/resources/js/pages/projects/Index.tsx) | [`pages/projects/index.tsx`](../php/resources/js/pages/projects/index.tsx) |
| 作成 | [`pages/projects/Create.tsx`](../go/resources/js/pages/projects/Create.tsx) | [`pages/projects/create.tsx`](../php/resources/js/pages/projects/create.tsx) |
| 表示・メンバー | [`pages/projects/Show.tsx`](../go/resources/js/pages/projects/Show.tsx) | [`pages/projects/show.tsx`](../php/resources/js/pages/projects/show.tsx) |
| 編集 | [`pages/projects/Edit.tsx`](../go/resources/js/pages/projects/Edit.tsx) | [`pages/projects/edit.tsx`](../php/resources/js/pages/projects/edit.tsx) |

- どちらも Inertia の `<Form>` で送る。検証エラーは `errors` に入って返ってくる
- PHP は Wayfinder が生成した関数で URL を作る（`ProjectController.update.form(project)`、`show(project)`）。Go には相当するものが無いので、URL を文字列で書いている（`` `/projects/${project.id}` ``）
- PHP はスターターキットの UI 部品（shadcn の `Button`、`Input`、`Badge`）とサイドバー、Go は雛形の素の Tailwind と前の章で作った `TextField`
- 削除とメンバーを外す操作は、ブラウザの `confirm` で確認してから送る（`onBefore`）

## テスト

### 両方で確かめていること

- ログインしていなければ一覧からログイン画面へ
- 一覧には自分が owner か member のプロジェクトだけが出る（メンバー数つき）
- 作ると作った人が owner として `project_user` に入る
- 名前が空・長すぎると検証エラー（作成・更新）
- member は表示できるが、編集・更新・削除は 403。`can` はすべて `false`
- メンバーでない人は表示・編集・更新・削除が 404
- owner は編集・削除でき、削除で `project_user` の行も消える
- owner はメールアドレスでメンバーを追加できる。空・形式違い・いない人・もうメンバー（owner 自身を含む）は検証エラー
- member のメンバー追加・削除は 403、メンバーでない人は 404
- owner は member を外せるが、owner 自身は外せない（403）。プロジェクトに所属していない人を外そうとすると 404

### 書き方の対応

| 何 | Go | PHP |
| --- | --- | --- |
| 403 / 404 | `.AssertForbidden()` / `.AssertNotFound()` | `->assertForbidden()` / `->assertNotFound()` |
| フォームへ戻って検証エラー | `client.From(path).Post(...).AssertRedirectBackWithErrors("name")` | `$this->from($path)->post(...)->assertRedirect($path)->assertSessionHasErrors('name')` |
| ページの props | `.AssertInertia("projects/Show").AssertProp("can", map[string]bool{...})` | `->assertInertia(fn (Assert $page) => $page->component('projects/show')->where('can', [...]))` |
| 中間テーブル | `client.AssertDatabaseHas("project_user", db.Values{...})` | `$this->assertDatabaseHas('project_user', [...])` |
| メンバーを足す下準備 | `model.AttachWith(ctx, &project, "members", ...)`（テストの `addMember`） | `$project->members()->attach(...)`（テストの `addMember`） |

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Project|Member|Outsider|Owner'

# PHP
cd php && ./vendor/bin/sail artisan test --filter=Project
```

ブラウザで: ログインして、上のナビ（Go）またはサイドバー（PHP）の「Projects」から作る。別のユーザーで登録してそのメールアドレスをメンバーに追加し、そのユーザーでログインし直すと、編集・削除のボタンが出ないことと、URL を直接開くと 403 になることが分かる。

## 読むファイル

- Go: [`routes/web.go`](../go/routes/web.go)、[`handlers/projects/projects.go`](../go/handlers/projects/projects.go)、[`handlers/projectmembers/projectmembers.go`](../go/handlers/projectmembers/projectmembers.go)、[`models/project.go`](../go/models/project.go)（Policy）、[`actions/projects.go`](../go/actions/projects.go)、[`tests/feature/projects_test.go`](../go/tests/feature/projects_test.go)、[`tests/feature/project_members_test.go`](../go/tests/feature/project_members_test.go)
- PHP: [`routes/web.php`](../php/routes/web.php)、[`app/Http/Controllers/ProjectController.php`](../php/app/Http/Controllers/ProjectController.php)、[`app/Http/Controllers/ProjectMemberController.php`](../php/app/Http/Controllers/ProjectMemberController.php)、[`app/Policies/ProjectPolicy.php`](../php/app/Policies/ProjectPolicy.php)、[`app/Http/Requests/`](../php/app/Http/Requests/)、[`tests/Feature/ProjectTest.php`](../php/tests/Feature/ProjectTest.php)、[`tests/Feature/ProjectMemberTest.php`](../php/tests/Feature/ProjectMemberTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `routing.md#resource-routes`、`routing.md#nested-resources`、`authorization.md`、`validation.md`、`models.md#finding-a-model-from-a-route`、`models.md#nested-models`、`model-relationships.md#querying-join-rows-directly`
