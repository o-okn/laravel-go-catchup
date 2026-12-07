# 04. タスク: 入れ子のルート・クエリの組み立て・ページネーション・部分更新

## やりたいこと

- プロジェクトの中のタスクを作る・見る・直す・消す（ソフトデリート）。プロジェクトのメンバーなら誰でもできる
- 担当者はそのプロジェクトのメンバーから選ぶ。メンバー以外を指定したら検証エラー
- 一覧はステータス・担当者・期限切れで絞り込み、期限・優先度で並べ替え、15 件ずつページを分ける。ページを移っても絞り込みは保つ
- ステータスだけを変える（todo → doing → done）操作は、ほかの項目に触らない部分更新にする
- 他のプロジェクトのタスクを URL の書き換えで触れないようにする

| URL | 何をする | ルート名 |
| --- | --- | --- |
| `GET /projects/{project}/tasks` | 一覧（`?status=&assignee=&overdue=1&sort=&page=`） | `projects.tasks.index` |
| `GET /projects/{project}/tasks/create`、`POST /projects/{project}/tasks` | 作成フォーム・作成 | `projects.tasks.create`、`projects.tasks.store` |
| `GET /projects/{project}/tasks/{task}` | 表示（ステータスのボタンつき） | `projects.tasks.show` |
| `GET /projects/{project}/tasks/{task}/edit`、`PUT` / `PATCH /projects/{project}/tasks/{task}` | 編集フォーム・更新（部分更新） | `projects.tasks.edit`、`projects.tasks.update` |
| `DELETE /projects/{project}/tasks/{task}` | ソフトデリート | `projects.tasks.destroy` |

どれもプロジェクトのメンバーだけが通れる。メンバーでない人は 404（[03 章](03-crud-and-policy.md)と同じ）。

## 入れ子のルートとスコープ付きバインディング

### Laravel（PHP）ではこう

[`routes/web.php`](../php/routes/web.php):

```php
Route::resource('projects.tasks', TaskController::class)->scoped();
```

コントローラーは `sail artisan make:controller TaskController --resource --model=Task --parent=Project --requests` で作った。`--parent` を付けると、各メソッドが `Project $project, Task $task` を受け取る形で生成される。

```php
public function show(Project $project, Task $task): Response
{
    Gate::authorize('view', $project);

    return Inertia::render('tasks/show', [
        'project' => $project,
        'task' => $task->load(['assignee', 'creator']),
    ]);
}
```

- `scoped()` があると、`{task}` は `$project->tasks()` 経由で探される。他のプロジェクトのタスクの ID を入れても見つからず 404
- `Task` は `SoftDeletes` なので、ゴミ箱のタスクもバインディングで 404 になる（`withTrashed()` を付けない限り）
- 認可はタスク用の Policy を作らず、`ProjectPolicy::view` を流用している。「メンバーなら何でもできる」ので、判断の材料はプロジェクトだけで足りる

### Laravel Go ではこう

[`routes/web.go`](../go/routes/web.go):

```go
route.Prefix("/projects/{project}").Name("projects.").Resource("tasks", routing.Resource{
	Index:   tasks.Index,
	Create:  tasks.Create,
	Store:   tasks.Store,
	Show:    tasks.Show,
	Edit:    tasks.Edit,
	Update:  tasks.Update,
	Destroy: tasks.Destroy,
})
```

[`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go) では、プロジェクトを認可してからタスクを親のリレーション経由で探す:

```go
func viewableTask(r *web.Request) (models.Project, models.Task, error) {
	project, err := viewableProject(r)
	if err != nil {
		return project, models.Task{}, err
	}

	task, err := model.Related[models.Task](&project, "tasks").FromRoute(r, "task")

	return project, task, err
}
```

- `model.Related[models.Task](&project, "tasks").FromRoute(r, "task")` が PHP の `scoped()` にあたる。`Project.Tasks` は `model:"has_many,scope=Untrashed"` なので、ゴミ箱のタスクも 404
- 認可は `models.ViewProject(&project)` を流用（PHP と同じ考え方）

### 違いと理由

- PHP は「ルートを `scoped()` にする」という宣言で、探し方がルーティング側に入る。Go は宣言が無く、ハンドラーで「どこから探すか」を書く。`model.FromRoute[models.Task](r, "task")` と書くとプロジェクトを見ずに探してしまうので、Go では書き方を間違えると他のプロジェクトのタスクに届く。そこを 1 か所（`viewableTask`）にまとめた
- 順番も違う。PHP はバインディング（ミドルウェア）が先に走り、そのあとコントローラーで `Gate::authorize`。Go は自分で書くので「プロジェクトを認可 → タスクを探す」の順にした。どちらでも、メンバーでない人には「タスクがあってもなくても 404」になる
- `PUT` と `PATCH` はどちらも `update` に来る（PHP の resource も Go の `Update` も同じ）

## クエリの組み立て（一覧の絞り込み・並べ替え）

### Laravel（PHP）ではこう

[`TaskController::index`](../php/app/Http/Controllers/TaskController.php):

```php
$filters = [
    'status' => $request->enum('status', TaskStatus::class),
    'assignee' => $request->integer('assignee') ?: null,
    'overdue' => $request->boolean('overdue'),
    'sort' => in_array($request->query('sort'), ['due_at', 'priority'], true) ? $request->query('sort') : '',
];

$tasks = $project->tasks()
    ->with('assignee')
    ->when($filters['status'], fn (Builder $query, TaskStatus $status) => $query->where('status', $status))
    ->when($filters['assignee'], fn (Builder $query, int $assignee) => $query->where('assignee_id', $assignee))
    ->when($filters['overdue'], fn (Builder $query) => $query->overdue())
    ->tap(fn (Builder $query) => match ($filters['sort']) {
        'due_at' => $query->orderBy('due_at')->orderBy('id'),
        'priority' => $query->orderByDesc('priority')->orderBy('id'),
        default => $query->orderByDesc('id'),
    })
    ->paginate(15)
    ->withQueryString();
```

- `$request->enum()` / `integer()` / `boolean()` は、変な値（`?status=bogus`）を `null` や `0` にして返す。一覧の絞り込みは間違った値で 422 にせず、無視して全部出す
- `when($value, fn)` は値が truthy のときだけ条件を足す。2 つ目の引数に値が渡ってくる
- 期限切れは [01 章](01-models.md)のローカルスコープ `overdue()` をそのまま使う
- 並べ替えの列は利用者の入力をそのまま `orderBy` に渡さず、決めた 2 つだけを許す

### Laravel Go ではこう

```go
type TaskFilters struct {
	Status   models.TaskStatus `json:"status"`
	Assignee *int64            `json:"assignee"`
	Overdue  bool              `json:"overdue"`
	Sort     string            `json:"sort"`
}

func (f *TaskFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.StatusTodo, models.StatusDoing, models.StatusDone)),
		rule.Field(&f.Sort, rule.In("due_at", "priority")),
	)
}

func Index(r *web.Request) *web.Response {
	// ...
	var filters TaskFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	tasks, err := model.Related[models.Task](&project, "tasks").
		With("assignee").
		When(filters.Status != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Assignee != nil, func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("assignee_id", *filters.Assignee)
		}).
		When(filters.Overdue, func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.Scope(models.OverdueTasks)
		}).
		Scope(sortedBy(filters.Sort)).
		Paginate(r, r.Page(perPage))
	// ...
}
```

- クエリ文字列は `r.Query[T]()` / `r.QueryInto(&v)` で構造体に読む（本文用の `r.Validate` とは別。`requests.md#query-string-input`）
- `r.Query` は任意の項目に甘い。`Rules()` の `rule.In` に合わない値や、型に合わない値（`?assignee=abc`）は、エラーにせずその項目だけ捨ててゼロ値にする。`rule.Required` を付けた項目だけが 400 になる
- `When(cond, fn)` は PHP の `when` と同じ。違いは、Go のクロージャーには値が渡らないので、外の `filters` を読むこと
- 並べ替えは `Scope(sortedBy(filters.Sort))` で、許した値ごとに `switch` する

### 違いと理由

- PHP は `Request` のヘルパー（`enum`、`integer`、`boolean`）で 1 項目ずつ読む。Go は「クエリ文字列の形」を構造体で宣言して一度に読む。許す値も `Rules()` に書けるので、PHP の `in_array` のような手書きの許可リストが要らない
- どちらも「おかしな値は無視」という同じ振る舞い。ただ、捨てたあとの値が違う。Go は構造体のゼロ値（`status` は `""`）、PHP は `null`。画面に返す `filters` の型もこの違いに合わせてある
- `?overdue=1` は Go では `bool` の項目に `true` として入る。PHP は `boolean()` が `1` を真にする

## ページネーション

### Laravel（PHP）ではこう

`->paginate(15)->withQueryString()`。`paginate` は `?page=` を読み、件数を数えるクエリと 1 ページ分のクエリを投げて `LengthAwarePaginator` を返す。Inertia の props に渡すと JSON（`data`、`current_page`、`last_page`、`total`、`links` など）になる。

`withQueryString()` が無いと、次のページの URL は `?page=2` だけになり、`?status=doing` が落ちる。

### Laravel Go ではこう

```go
tasks, err := model.Related[models.Task](&project, "tasks").
	// ...
	Paginate(r, r.Page(perPage))

return inertia.Render("tasks/Index", inertia.Props{
	"tasks": tasks.WithQueryString(),
	// ...
})
```

- `r.Page(15)` が `?page=` を読み、`Paginate` が `*pagination.Paginator[models.Task]` を返す（`pagination.md`）。JSON の形は PHP と同じで、同じ React の部品で描ける
- `WithQueryString()` は新しい Paginator を返す（元は変わらない）ので、戻り値を props に入れる
- `With("assignee")` の eager load はページの分だけに効く

### 違いと理由

- 書き方も JSON の形もほぼ同じ。どちらも並び順が決まっていないとページ間で行が入れ替わるので、最後に `id` を足している
- Go のドキュメントは `WithQueryString` のかわりに `Appends(url.Values{...})` で「読んだ項目だけ」を残す書き方も勧めている。今回は PHP と並べやすいよう `WithQueryString` にした
- 画面の「« Previous」「Next »」は HTML エンティティで来るので、どちらの画面も `dangerouslySetInnerHTML` で描く（[`Pagination.tsx`](../go/resources/js/components/Pagination.tsx)、[`pagination.tsx`](../php/resources/js/components/pagination.tsx)）

## 作成・更新のバリデーション

### Laravel（PHP）ではこう

[`StoreTaskRequest`](../php/app/Http/Requests/StoreTaskRequest.php):

```php
public function authorize(): Response
{
    return Gate::inspect('view', $this->project());
}

public function rules(): array
{
    return [
        'title' => ['required', 'string', 'max:255'],
        'body' => ['nullable', 'string', 'max:10000'],
        'status' => ['nullable', Rule::enum(TaskStatus::class)],
        'priority' => ['required', Rule::enum(TaskPriority::class)],
        'due_at' => ['nullable', 'date_format:Y-m-d'],
        'assignee_id' => ['nullable', 'integer', $this->projectMember()],
    ];
}

protected function projectMember(): Exists
{
    return Rule::exists('project_user', 'user_id')->where('project_id', $this->project()->id);
}
```

- `Rule::enum` は PHP の enum の値だけを許す（`priority` は int の enum なので `"3"` も通る）
- 担当者は `Rule::exists('project_user', 'user_id')->where('project_id', ...)` で「このプロジェクトの `project_user` に行がある人」だけにする。`users` に居るだけでは通らない
- `authorize` を `Gate::inspect` にしているのは、拒否を 404 にするため（[03 章](03-crud-and-policy.md)と同じ）

### Laravel Go ではこう

```go
type NewTask struct {
	Title      string            `json:"title"`
	Body       *string           `json:"body"`
	Status     models.TaskStatus `json:"status"`
	Priority   models.Priority   `json:"priority"`
	DueAt      *date.Date        `json:"due_at"`
	AssigneeID *int64            `json:"assignee_id"`
}

func (f *NewTask) Rules(r *web.Request) (validation.Rules, error) {
	members, err := memberRule(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(10000)),
		rule.Field(&f.Status, rule.In(models.StatusTodo, models.StatusDoing, models.StatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityLow, models.PriorityMedium, models.PriorityHigh)),
		rule.Field(&f.AssigneeID, members),
	), nil
}

func memberRule(r *web.Request) (rule.ExistsRule, error) {
	project, err := r.PathInt("project")
	if err != nil {
		return rule.ExistsRule{}, err
	}

	return rule.Exists("project_user", "user_id").
		Where("project_id", project).
		Message("The assignee must be a member of this project."), nil
}
```

- ルートのパラメーターで条件が変わる規則は、`Rules(r *web.Request)` と request を受け取る形にする（`validation.md#filtering-rows`）
- `rule.Exists(table, column).Where(...)` が PHP の `Rule::exists(...)->where(...)` にあたる。モデルの無い中間テーブルなので `model.Exists` ではなく `rule.Exists`
- enum は `rule.In(定数...)`。型（`string`、`*int64`、`date.Date`）が合わない値は規則より前に落ちる
- 期限は `<input type="date">` の `2026-12-24` を `*date.Date` で受ける

### 期限の保存

`due_at` は timestamp の列だが、画面では日付だけを扱う。そこで両方とも「その日の 23:59:59（UTC）」で保存している。[01 章](01-models.md#スコープよく使う絞り込み)の「期限切れ」スコープは `due_at < now()` なので、こうしておくと期限の当日中は期限切れにならない。

- Go: `due.AddDays(1).In(time.UTC).Add(-time.Second)`（`endOfDay`）
- PHP: `Carbon::createFromFormat('Y-m-d', ...)->setTime(23, 59, 59)`（`StoreTaskRequest::taskAttributes`）

## 部分更新のバリデーション

編集フォームは全部の項目を送るが、表示画面のステータスのボタンは `status` だけを `PATCH` で送る。送られなかった項目は今の値のまま、送られた項目だけ検証して書く。

### Laravel（PHP）ではこう

[`UpdateTaskRequest`](../php/app/Http/Requests/UpdateTaskRequest.php) は `StoreTaskRequest` を継承して、規則に `sometimes` を付ける:

```php
return [
    'title' => ['sometimes', 'required', 'string', 'max:255'],
    'body' => ['sometimes', 'nullable', 'string', 'max:10000'],
    'status' => ['sometimes', 'required', Rule::enum(TaskStatus::class)],
    'priority' => ['sometimes', 'required', Rule::enum(TaskPriority::class)],
    'due_at' => ['sometimes', 'nullable', 'date_format:Y-m-d'],
    'assignee_id' => ['sometimes', 'nullable', 'integer', $this->projectMember()],
];
```

```php
$task->update($request->taskAttributes());
```

- `sometimes` は「キーがあるときだけ検証する」。`validated()` には送られたキーだけが入るので、そのまま `update` に渡せば送られた列だけが変わる
- `sometimes` + `required` で「送るなら空は駄目」。`nullable` なら「送って空にすると消す」

### Laravel Go ではこう

```go
type TaskChanges struct {
	Title      validation.Sometimes[string]            `json:"title"`
	Body       validation.Sometimes[*string]           `json:"body"`
	Status     validation.Sometimes[models.TaskStatus] `json:"status"`
	Priority   validation.Sometimes[models.Priority]   `json:"priority"`
	DueAt      validation.Sometimes[*date.Date]        `json:"due_at"`
	AssigneeID validation.Sometimes[*int64]            `json:"assignee_id"`
}
```

```go
func (f *TaskChanges) Values() db.Values {
	values := db.Values{
		"title":       f.Title,
		"body":        f.Body,
		"status":      f.Status,
		"priority":    f.Priority,
		"assignee_id": f.AssigneeID,
	}
	if due, ok := f.DueAt.Get(); ok {
		values["due_at"] = endOfDay(due)
	}

	return values
}

// Update
if err := actions.UpdateTask(r, &task, form.Values()); err != nil {
	return web.Fail(err)
}
```

（`Values()` と `actions.UpdateTask` は JSON API でも使うため [09 章](09-json-api.md)で切り出した。`actions.UpdateTask` は保存して担当者の通知を出す）

- `validation.Sometimes[T]` は「送られたか（`Present`）」と「値（`Value`）」を持つ。送られなかった項目は規則を全部飛ばす（`validation.md` の `Sometimes`）
- `Sometimes` のまま `db.Values` に入れると、送られなかった列は UPDATE から外れる。変換が要る `due_at` だけは `Get()` で取り出して自分で入れる
- ポインターの `Sometimes[*string]` は「送って空 → `nil` → 列を NULL に」。ポインターでない `Sometimes[string]` に `rule.Required` を付けると「送るなら空は駄目」

### 違いと理由

- PHP は規則の文字列（`sometimes`）で「任意」を表し、値は配列のまま。Go は型（`Sometimes[T]`）で表すので、作成用（`NewTask`）と更新用（`TaskChanges`）は別の構造体になる。PHP は継承で規則だけを差し替えた
- どちらも「送られなかった」と「空で送られた」を区別できる。空文字はどちらも既定のミドルウェアで `null` になる

## メンバーを外したときの担当者

担当者は「プロジェクトのメンバー」なので、[03 章](03-crud-and-policy.md)のメンバーを外す操作で、そのプロジェクトの担当タスク（ゴミ箱のものも）を未割り当てに戻すようにした。外すのと戻すのは同じトランザクション。

- Go: [`actions.RemoveProjectMember`](../go/actions/projects.go)（`model.Detach` と `model.Query[models.Task]()...Update`）
- PHP: [`ProjectMemberController::destroy`](../php/app/Http/Controllers/ProjectMemberController.php)（`detach` と `$project->tasks()->withTrashed()->...->update`）

## 画面（Inertia + React）

| ページ | Go | PHP |
| --- | --- | --- |
| 一覧（絞り込み・ページ） | [`pages/tasks/Index.tsx`](../go/resources/js/pages/tasks/Index.tsx) | [`pages/tasks/index.tsx`](../php/resources/js/pages/tasks/index.tsx) |
| 作成 | [`pages/tasks/Create.tsx`](../go/resources/js/pages/tasks/Create.tsx) | [`pages/tasks/create.tsx`](../php/resources/js/pages/tasks/create.tsx) |
| 表示・ステータス変更 | [`pages/tasks/Show.tsx`](../go/resources/js/pages/tasks/Show.tsx) | [`pages/tasks/show.tsx`](../php/resources/js/pages/tasks/show.tsx) |
| 編集 | [`pages/tasks/Edit.tsx`](../go/resources/js/pages/tasks/Edit.tsx) | [`pages/tasks/edit.tsx`](../php/resources/js/pages/tasks/edit.tsx) |

- 絞り込みは `<Form method="get">`（PHP は `TaskController.index.form(project)`）。Inertia が入力をクエリ文字列にして一覧を開き直す
- ステータスのボタンは、Go は `<Link method="patch" data={{ status }}>`、PHP は `TaskController.update.form.patch(...)` の `<Form>` に hidden の `status`
- 担当者などの選択は素の `<select>`。PHP のスターターキットの `Select`（Radix）は空の値（「未割り当て」「指定なし」）を持てないため
- プロジェクトの表示画面に「Tasks」へのリンクを足した

## テスト

### 両方で確かめていること

- ログインしていなければタスク一覧からログイン画面へ
- メンバーは作成でき、作った人が `creator_id`、期限はその日の 23:59:59（UTC）
- タイトルが空・優先度やステータスが範囲外・期限が日付でないと検証エラー
- メンバー以外を担当者にすると、作成でも更新でも検証エラー
- メンバーは編集でき、空にした本文・期限は NULL になる
- ステータスだけを `PATCH` すると、ほかの項目（タイトル・担当者・期限）は変わらない。空のステータスは検証エラー
- 削除はソフトデリート。消したタスクは表示が 404、一覧にも出ない
- メンバーでない人は一覧・作成・表示・編集・更新・削除がすべて 404
- 自分のプロジェクトの URL に他のプロジェクトのタスクの ID を入れると 404
- 絞り込み（ステータス・担当者・期限切れ）。完了済みの期限切れ、ゴミ箱、他のプロジェクトのタスクは出ない。変な値は無視して全部出す
- 並べ替え（新しい順・期限が近い順で期限なしは最後・優先度が高い順）
- 17 件で 2 ページ、1 ページ目が 15 件、次のページの URL に `status=doing` が残る
- メンバーを外すと、そのプロジェクトで担当していたタスクだけ未割り当てになる

### 書き方の対応

| 何 | Go | PHP |
| --- | --- | --- |
| プロジェクトの中にタスクを作る | `factories.Task.For("project", &project).Recycle(&project).For("creator", &user)`（テストの `taskIn`） | `Task::factory()->for($project)->for($user, 'creator')` |
| ページの props | `.AssertProp("tasks.total", 17)`、件数は `AssertInertiaMatches(func(p *webtest.JSON) { p.Count("tasks.data", 15).Etc() })` | `->assertInertia(fn (Assert $page) => $page->where('tasks.total', 17)->has('tasks.data', 15))` |
| props の値を取り出す | `.Prop[string]("tasks.next_page_url")` | `->inertiaProps('tasks.data')` |
| ソフトデリート | `AssertModelExists` と `deleted_at` が NULL でないこと | `$this->assertSoftDeleted($task)` |

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Task|Assign|Outsider'

# PHP
cd php && ./vendor/bin/sail artisan test --filter=TaskTest
```

ブラウザで: プロジェクトの画面の「Tasks」からタスクを作り、一覧で絞り込みと並べ替えを試す。16 件以上作るとページが分かれ、2 ページ目へ移っても絞り込みが残る。

## 読むファイル

- Go: [`routes/web.go`](../go/routes/web.go)、[`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go)、[`actions/tasks.go`](../go/actions/tasks.go)（`UpdateTask`・`TrashTask`）、[`actions/projects.go`](../go/actions/projects.go)、[`tests/feature/tasks_test.go`](../go/tests/feature/tasks_test.go)
- PHP: [`routes/web.php`](../php/routes/web.php)、[`app/Http/Controllers/TaskController.php`](../php/app/Http/Controllers/TaskController.php)、[`app/Http/Requests/StoreTaskRequest.php`](../php/app/Http/Requests/StoreTaskRequest.php)、[`app/Http/Requests/UpdateTaskRequest.php`](../php/app/Http/Requests/UpdateTaskRequest.php)、[`tests/Feature/TaskTest.php`](../php/tests/Feature/TaskTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `routing.md#nested-resources`、`requests.md#query-string-input`、`pagination.md`、`validation.md`（`Sometimes`、`filtering-rows`、日付）、`time.md#calendar-dates`
