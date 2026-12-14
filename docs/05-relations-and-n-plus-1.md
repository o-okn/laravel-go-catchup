# 05. コメントとタグ: Eager Loading と N+1、多対多の付け外し

## やりたいこと

- タスクの詳細でコメントを投稿・削除する。削除できるのは自分のコメントだけ
- タグはプロジェクトごとに作り、タスクに付け外しする（多対多）
- タスク一覧にタグ・コメント数・担当者名を出す。**一覧を開いたときのクエリ数が、タスクの件数に比例しないようにする**（N+1 を起こさない）

| URL | 何をする | ルート名 |
| --- | --- | --- |
| `POST /projects/{project}/tasks/{task}/comments` | コメントを投稿 | `projects.tasks.comments.store` |
| `DELETE /projects/{project}/tasks/{task}/comments/{comment}` | 自分のコメントを削除 | `projects.tasks.comments.destroy` |
| `POST /projects/{project}/tags` | プロジェクトにタグを作る（タスクの画面から） | `projects.tags.store` |
| `PUT /projects/{project}/tasks/{task}/tags` | タスクのタグを、送ったものちょうどにする | `projects.tasks.tags.update` |

どれもプロジェクトのメンバーだけが通れる。メンバーでない人は 404（[03 章](03-crud-and-policy.md)と同じ）。メンバーが他人のコメントを消そうとしたら 403。

テーブル（`comments`、`tags`、`tag_task`）とモデルのリレーションは [01 章](01-models.md)で作ってある。この章で足したのは、読み込み方と画面とルート。

## N+1 とは

一覧で 15 件のタスクを出し、それぞれの担当者名を出すとする。タスクを 1 回のクエリで取り、ループの中で 1 件ずつ担当者を取ると、クエリは 1 + 15 回になる。件数が増えるほど増える。これが N+1。

Eager Loading は「タスクを取ったあと、全タスクの担当者を 1 回でまとめて取る」こと。リレーション 1 つにつき 1 クエリなので、件数によらず一定になる。

## 一覧の Eager Loading

### Laravel（PHP）ではこう

[`TaskController::index`](../php/app/Http/Controllers/TaskController.php):

```php
$tasks = $project->tasks()
    ->with(['assignee', 'tags' => fn (BelongsToMany $query) => $query->orderBy('name')->orderBy('tags.id')])
    ->withCount('comments')
    // ...絞り込みと並べ替え
    ->paginate(15)
    ->withQueryString();
```

- `with('assignee')` で担当者を、`with(['tags' => fn ...])` で並び順を付けてタグを、まとめて読む
- `withCount('comments')` はコメントを読まずに件数だけを取る。`SELECT ... (SELECT count(*) FROM comments WHERE ...) AS comments_count` の形の副問い合わせになり、各タスクに `comments_count` 属性が付く
- 属性 `comments_count` は宣言しなくてよい。Eloquent のモデルは属性を連想配列で持つので、クエリが返した列がそのまま属性になる

### Laravel Go ではこう

[`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go) の `Index`:

```go
tasks, err := model.Related[models.Task](&project, "tasks").
	With("assignee").
	WithQuery("tags", tagsByName).
	WithCount("comments").
	// ...絞り込みと並べ替え
	Paginate(r, r.Page(perPage))
```

```go
func tagsByName(q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
	return q.OrderBy("name").OrderBy("id")
}
```

- `With` が PHP の `with`、並び順などを付けたいときは `WithQuery`（PHP の `with(['tags' => fn ...])`）
- `WithCount("comments")` の結果を入れるフィールドを [`models/task.go`](../go/models/task.go) に宣言する必要がある。名前はリレーション名 + `Count`、タグは `model:"count"`。宣言がないと panic する

```go
type Task struct {
	// ...
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
	Tags     []Tag     `json:"tags,omitzero" model:"belongs_to_many"`

	CommentsCount *int `json:"comments_count,omitzero" model:"count"`
}
```

- `*int` + `omitzero` にしておくと、数えなかったときは JSON から消え、数えて 0 件のときは `"comments_count": 0` が出る（同梱ドキュメント `model-relationships.md#counting-related-models` の説明どおり）

## 遅延読み込み（Eloquent）と「読まないと空」（Laravel Go）

ここが一番大きな設計の違い。

### Laravel（PHP）: 読み忘れても裏でクエリが走る

Eloquent では、読み込んでいないリレーションをプロパティとして触ると、その場でクエリが走る（遅延読み込み、lazy loading）。

```php
foreach ($project->tasks as $task) {
    echo $task->assignee->name;   // 1 件ごとに SELECT * FROM users WHERE id = ?
}
```

動くので気づきにくい。そこで開発中だけ遅延読み込みを例外にする。[`AppServiceProvider`](../php/app/Providers/AppServiceProvider.php):

```php
Model::preventLazyLoading(! app()->isProduction());
```

- 本番では止めない（例外でページを落とすより、遅くても表示するほうがよい、という Laravel 公式の推奨どおり）
- 例外になるのは、**2 件以上を返したクエリ**から来たモデルだけ。`Task::find($id)->tags` のように 1 件だけ取ったモデルの遅延読み込みは N+1 にならないので通る（`Eloquent\Builder::hydrate` が件数を見て `preventsLazyLoading` を立てる）。[`tests/Feature/TagTest.php`](../php/tests/Feature/TagTest.php) の「lazy loading from a list is an error outside production」で確かめている
- Inertia に渡すときの JSON 化（`toArray`）は読み込み済みのリレーションしか含めないので、JSON 化で遅延読み込みが起きることはない。起きるのは PHP のコードでリレーションに触ったとき

### Laravel Go: リレーションはただのフィールド

Laravel Go のリレーションは構造体のフィールド（`Task.Assignee *User`、`Task.Tags []Tag`）で、触っても何も起きない。読むのは `With` / `model.Load` / `model.Related` を呼んだときだけ。

| 読み込まずに触ったとき | 結果 |
| --- | --- |
| `belongs_to`（`task.Assignee`） | `nil`。`task.Assignee.Name` は nil ポインタで panic |
| `has_many` / `belongs_to_many`（`task.Tags`） | 空。`range` しても 0 件で、エラーにならない |
| `count`（`task.CommentsCount`） | `nil` |

同梱ドキュメントの言い方では「Reading a relationship field never runs a query behind the scenes」（`model-relationships.md`）。

- **N+1 は書けない**: ループの中でクエリを走らせるには、ループの中に `model.Load(r, ...)` などを自分で書くしかない。`r`（context）を渡す呼び出しがクエリの目印になる
- **代わりに「読み忘れ」が静かに起きる**: `With("tags")` を忘れると、エラーにならずタグが 0 個の画面になる。例外になる PHP とは逆向きの失敗。だからテストで「タグが出ていること」を props で確かめる（`AssertProp("tasks.data.0.tags.0.name", "bug")`）

### JSON に出る形の違い

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 読み込んでいないリレーション | キーが出ない | キーが出ない（`omitzero`） |
| 読み込んだが 0 件（`tags`、`comments`） | `[]` | `[]` |
| 読み込んだが相手がいない `belongs_to`（担当者なし） | `"assignee": null` | キーが出ない（`*User` が nil なので `omitzero` で消える） |

フロントの型は `assignee?: User | null`、`tags?: Tag[]` にして、`task.assignee?.name`、`task.tags ?? []` のように両方を受けられる書き方にしている。

## 詳細ページ: 持っているモデルに後から読み込む

### Laravel（PHP）ではこう

```php
'task' => $task->load([
    'assignee',
    'creator',
    'tags' => fn (BelongsToMany $query) => $query->orderBy('name')->orderBy('tags.id'),
    'comments' => fn (HasMany $query) => $query->with('user')->oldest()->orderBy('id'),
]),
'tags' => $project->tags()->orderBy('name')->orderBy('id')->get(),
```

コメントの投稿者は `comments` のクエリの中で `with('user')` して、コメント何件でも 1 クエリで読む。

### Laravel Go ではこう

```go
if err := model.Load(r, &task, "assignee", "creator"); err != nil {
	return web.Fail(err)
}

if err := model.LoadQuery(r, &task, "tags", tagsByName); err != nil {
	return web.Fail(err)
}

if err := model.LoadQuery(r, &task, "comments", oldestFirst); err != nil {
	return web.Fail(err)
}
```

```go
func oldestFirst(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
	return q.With("user").OrderBy("created_at").OrderBy("id")
}
```

- `model.Load` は名前を並べられるが、条件（並び順）を付けたいものは `model.LoadQuery` で 1 つずつ
- `LoadQuery` の関数の中で `With("user")` すると入れ子で読める（PHP の `$query->with('user')` と同じ）。`"comments.user"` という点つきの名前でも読めるが、そうするとコメントの並び順を付けられない
- タスクは `viewableTask` がルートから探したものなので、後から読み込む `Load` 系を使った。最初のクエリに `With` を付けてもよいが、プロジェクトの認可 → タスクの検索、の順を崩さないためにこうしている

## 多対多の付け外し（sync）

タスクの画面のチェックボックスで、付けたいタグを全部送る。サーバーは「送られたものちょうど」にする（足りないものを付け、余分なものを外す）。

### Laravel（PHP）ではこう

[`TaskTagController`](../php/app/Http/Controllers/TaskTagController.php):

```php
$task->tags()->sync($request->validated('tag_ids') ?? []);
```

[`UpdateTaskTagsRequest`](../php/app/Http/Requests/UpdateTaskTagsRequest.php):

```php
return [
    'tag_ids' => ['bail', 'nullable', 'array', 'max:20'],
    'tag_ids.*' => [
        'bail',
        'integer',
        'distinct',
        Rule::exists('tags', 'id')->where('project_id', $this->project()->id),
    ],
];
```

ルートは「タスクに 1 つだけあるタグの集合」なので、ID を持たない singleton リソースにした。

```php
Route::scopeBindings()->group(function () {
    Route::singleton('projects.tasks.tags', TaskTagController::class)->only(['update']);
});
```

`Route::singleton` には `Route::resource` の `->scoped()` がないので、`Route::scopeBindings()` のグループで囲んで、`{task}` を `{project}` の中から探させている（他のプロジェクトのタスクは 404）。

### Laravel Go ではこう

[`handlers/tasktags/tasktags.go`](../go/handlers/tasktags/tasktags.go):

```go
type TaskTags struct {
	TagIDs []int64 `json:"tag_ids"`
}

func (f *TaskTags) Rules(r *web.Request) (validation.Rules, error) {
	// ...
	return validation.For(f,
		rule.Field(&f.TagIDs, rule.Bail, rule.Max(20), rule.Each(
			rule.Bail,
			rule.Distinct,
			rule.Exists("tags", "id").Where("project_id", project).Message("Pick tags from this project."),
		)),
	), nil
}
```

```go
if _, err := model.Sync(r, &task, "tags", form.TagIDs); err != nil {
	return web.Fail(err)
}
```

```go
route.Prefix("/projects/{project}/tasks/{task}").Name("projects.tasks.").Singleton("tags", routing.Singleton{
	Update: tasktags.Update,
})
```

- `model.Sync` は PHP の `sync()` と同じ動き（トランザクションの中で付け外し）。戻り値の `model.Changes` に付けた ID・外した ID が入る（通知などに使える。今回は使わない）
- 何もチェックしないと `tag_ids` が送られず、`TagIDs` は nil → `Sync` で全部外れる。PHP 側も `?? []` で同じにしている
- Laravel Go は「Index・Show・…の 7 つに当てはまらない操作は、別のリソースのパッケージにする」方針（`writing-laravel-go-apps` スキル）。タスクのハンドラに `UpdateTags` を足さず、`handlers/tasktags` を作った

### 検証にも N+1 がある

`rule.Each(rule.Exists(...))`（Go）も `'tag_ids.*' => [Rule::exists(...)]`（PHP）も、項目 1 つごとに 1 クエリ走る。Go の同梱ドキュメントにも「That runs one query per item, so limit how many items the list may hold with `rule.Max`」とある。両方 `max:20` / `rule.Max(20)` で上限を付け、前に `bail` を置いて、件数が多すぎるときは 1 件も問い合わせないようにした。

## コメントの削除と Policy

自分のコメントだけ消せる。認可は 2 段で、先にプロジェクト（メンバーでなければ 404）、次にコメント（他人のなら 403）。

### Laravel（PHP）ではこう

`sail artisan make:policy CommentPolicy --model=Comment` で作り、使う `delete` だけ残した。[`CommentPolicy`](../php/app/Policies/CommentPolicy.php):

```php
public function delete(User $user, Comment $comment): Response
{
    return $comment->user_id === $user->id
        ? Response::allow()
        : Response::deny('You can only delete your own comments.');
}
```

```php
public function destroy(Project $project, Task $task, Comment $comment): RedirectResponse
{
    Gate::authorize('view', $project);
    Gate::authorize('delete', $comment);
    // ...
}
```

`Route::resource('projects.tasks.comments', ...)->scoped()` なので、別のタスクのコメント ID を入れても 404。

### Laravel Go ではこう

[`models/comment.go`](../go/models/comment.go):

```go
func DeleteComment(comment *Comment) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if comment.UserID != user.ID {
			return auth.Deny("You can only delete your own comments.")
		}

		return nil
	}
}
```

[`handlers/comments/comments.go`](../go/handlers/comments/comments.go):

```go
project, task, err := viewableTask(r)   // プロジェクトの認可 → タスクを探す
// ...
comment, err := model.Related[models.Comment](&task, "comments").FromRoute(r, "comment")
// ...
if err := auth.Authorize(r, models.DeleteComment(&comment)); err != nil {
	return web.Fail(err)
}
```

`viewableTask` は `handlers/tasks` の非公開関数と同じ中身を、`handlers/comments` と `handlers/tasktags` にも置いた。Go では別のパッケージの非公開関数は呼べず、かといって 10 行ほどのために共通のパッケージを作るのは Laravel Go のスキルが避けるよう言っている「helpers / common」になるため。

## 違いと理由

- **遅延読み込みの有無**: PHP は動的にプロパティを解決できるので、触った瞬間にクエリを走らせられる。便利だが N+1 が見えない。Go の構造体のフィールドは触っても何も実行できないし、Laravel Go は「クエリには必ず context を渡す」作りなので、裏でクエリを走らせる余地がそもそもない。PHP は `preventLazyLoading` で後から禁止し、Go は最初から無い
- **失敗のしかたが逆**: PHP（開発中）は読み忘れが例外になる。Go は読み忘れが空の画面になる。Go 側はテストで props の中身を確かめないと気づけない
- **件数の入れ物**: PHP は属性が連想配列なので `comments_count` が勝手に生える。Go は型を先に決めるので `CommentsCount *int` を宣言する
- **JSON の null**: Go の `omitzero` は nil ポインタのキーごと消すので、PHP の `"assignee": null` と形が違う。フロントは両方を受けられるように書く

## テスト: クエリ数が件数に比例しないこと

一覧を 1 件で開いたときと 10 件で開いたときのクエリ数が同じことを確かめる。各タスクには別々の担当者・タグ・コメントを付けておく（全部同じだと、たまたま 1 クエリで済む書き方でも通ってしまうため）。

### Laravel（PHP）ではこう

[`tests/Feature/TagTest.php`](../php/tests/Feature/TagTest.php):

```php
$queriesForTheList = function (int $tasks) use ($project, $user): int {
    DB::flushQueryLog();
    DB::enableQueryLog();
    $this->actingAs($user)->get(route('projects.tasks.index', $project))->assertOk() /* ... */;
    DB::disableQueryLog();

    return count(DB::getQueryLog());
};

$addTaskWithEverything();
$one = $queriesForTheList(1);
foreach (range(1, 9) as $_) {
    $addTaskWithEverything();
}
$ten = $queriesForTheList(10);

expect($ten)->toBe($one);
```

`DB::enableQueryLog()` のあいだに走ったクエリが `DB::getQueryLog()` に溜まる。工場（factory）でデータを作るクエリを数えないよう、リクエストの直前に `flushQueryLog` する。

### Laravel Go ではこう

Laravel Go にはクエリログを溜める仕組みはないが、`laravel.Options` の `QueryListener` が「成功したクエリごとに呼ばれる関数」（同梱ドキュメント `database.md#listening-for-queries`）。テストでは `laraveltest.OptionFunc` でその 1 テストのアプリの `Options` を書き換えられる（`packages.md` に例がある）。[`tests/feature/tags_test.go`](../go/tests/feature/tags_test.go):

```go
func countingQueries(n *atomic.Int64) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) {
			n.Add(1)
		}
	})
}
```

```go
var queries atomic.Int64
client := tests.New(t, countingQueries(&queries))
// ...
queriesForTheList := func(tasks int) int64 {
	queries.Store(0)
	client.ActingAs(&user).Get(tasksPath(&project)).AssertOK().AssertProp("tasks.total", tasks)

	return queries.Load()
}
```

- `tests.New(t, ...)` の可変長引数に渡すだけで、アプリの作り方（`bootstrap.Options()`）には手を入れない
- リスナーはトランザクションの savepoint なども数える。比べるのは同じ手順の 2 回なので、絶対数ではなく「同じかどうか」を見る
- リスナーはクエリを走らせたゴルーチンから呼ばれる。テストのゴルーチンと同じとは限らないので、カウンタは `atomic.Int64` にした

### N+1 を入れたら落ちることも確かめた

一時的に一覧のハンドラ／コントローラに「タスクごとにコメント数を数える」ループ（Go は `model.LoadCount`、PHP は `$task->loadCount('comments')`）を入れると、どちらのテストも「1 件のときより 10 件のときのほうがクエリが多い」で落ちた（コミットには入れていない）。

### ほかに確かめていること（両方）

- メンバーはコメントできる。本文は必須。詳細ではコメントが古い順に投稿者名つきで並ぶ
- 投稿者だけがコメントを消せる（他のメンバーは 403）。メンバー以外は 404。別のタスクの URL からは消せない（404）
- タグの名前はプロジェクトの中で一意（別のプロジェクトなら同じ名前でよい）
- タスクのタグは送ったものちょうどになる（付け替え・全部外す）。他のプロジェクトのタグは付けられない（`tag_ids.0` の検証エラー）
- 一覧にタグ（名前順）・コメント数・担当者名が出る
- 詳細もコメントの件数（投稿者がみな別の人）によらずクエリ数が同じ

## 画面

| | Go | PHP |
| --- | --- | --- |
| 一覧 | [`pages/tasks/Index.tsx`](../go/resources/js/pages/tasks/Index.tsx): タイトルの横にタグ、右にコメント数 | [`pages/tasks/index.tsx`](../php/resources/js/pages/tasks/index.tsx): 同じ（タグは `Badge`） |
| 詳細 | [`pages/tasks/Show.tsx`](../go/resources/js/pages/tasks/Show.tsx): タグのチェックボックスと「Save tags」、新しいタグの欄、コメント一覧と投稿欄 | [`pages/tasks/show.tsx`](../php/resources/js/pages/tasks/show.tsx): 同じ（shadcn の `Checkbox`・`Input`、Wayfinder の `TaskTagController.update.form(...)`） |

コメントの「Delete」は自分のコメントにだけ出す（`comment.user_id === auth.user.id`）。画面で隠すだけでなく、サーバーの Policy でも止めている。

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Comment|Tag|TaskList|TaskPage'

# PHP
cd php && ./vendor/bin/sail artisan test --filter='CommentTest|TagTest'
```

ブラウザで: タスクの詳細で「New tag」からタグを作り、チェックして「Save tags」。コメントを投稿・削除する。一覧に戻ると、タグとコメント数が出ている。

## 読むファイル

- Go: [`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go)、[`handlers/comments/comments.go`](../go/handlers/comments/comments.go)、[`handlers/tags/tags.go`](../go/handlers/tags/tags.go)、[`handlers/tasktags/tasktags.go`](../go/handlers/tasktags/tasktags.go)、[`models/comment.go`](../go/models/comment.go)、[`models/task.go`](../go/models/task.go)、[`routes/web.go`](../go/routes/web.go)、[`tests/feature/comments_test.go`](../go/tests/feature/comments_test.go)、[`tests/feature/tags_test.go`](../go/tests/feature/tags_test.go)
- PHP: [`app/Http/Controllers/TaskController.php`](../php/app/Http/Controllers/TaskController.php)、[`app/Http/Controllers/CommentController.php`](../php/app/Http/Controllers/CommentController.php)、[`app/Http/Controllers/TagController.php`](../php/app/Http/Controllers/TagController.php)、[`app/Http/Controllers/TaskTagController.php`](../php/app/Http/Controllers/TaskTagController.php)、[`app/Policies/CommentPolicy.php`](../php/app/Policies/CommentPolicy.php)、[`app/Providers/AppServiceProvider.php`](../php/app/Providers/AppServiceProvider.php)、[`routes/web.php`](../php/routes/web.php)、[`tests/Feature/CommentTest.php`](../php/tests/Feature/CommentTest.php)、[`tests/Feature/TagTest.php`](../php/tests/Feature/TagTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `model-relationships.md`（`#eager-loading`、`#constraining-eager-loads`、`#counting-related-models`、`#loading-into-models-you-already-have`、`Sync`）、`database.md#listening-for-queries`、`packages.md`（`laraveltest.OptionFunc`）、`routing.md#singleton-resources`、`validation.md`（`rule.Each` と `Exists`）
