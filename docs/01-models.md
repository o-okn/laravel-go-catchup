# 01. データモデル: マイグレーション・モデル・リレーション・enum・ファクトリー

## やりたいこと

タスク管理の土台になるテーブルとモデルを両方に作る。画面はまだ作らない。

| テーブル | 列 | 関係 |
| --- | --- | --- |
| `users` | 雛形のまま | |
| `projects` | `name`、`description`、`owner_id` | オーナー（`users`）に属する |
| `project_user` | `project_id`、`user_id`、`role`（owner / member）、タイムスタンプ | プロジェクトとユーザーの多対多。役割は中間テーブルに持つ |
| `tasks` | `project_id`、`title`、`body`、`status`（todo / doing / done）、`priority`（1〜3）、`due_at`、`assignee_id`（null 可）、`creator_id`、`deleted_at`（`completed_at` は [11 章](11-workflows-vs-batches.md#完了した日時を持たせたcompleted_at)で足した） | プロジェクトに属する。担当者・作成者は `users`。ソフトデリート |
| `comments` | `task_id`、`user_id`、`body` | タスクとユーザーに属する |
| `tags` | `project_id`、`name`（プロジェクト内で一意） | タグはプロジェクトごと |
| `tag_task` | `tag_id`、`task_id` | タグとタスクの多対多 |

`priority` は 1（低）〜 3（高）の整数にした。文字列より並べ替えが素直で、PHP の int の backed enum と Go の整数の型付き定数の両方を見せられる。

テーブルの形は両方でそろえてある（列名・型・既定値・外部キー・インデックス）。同じデータを両方のアプリで読めるようにするため。

## マイグレーション

### Laravel（PHP）ではこう

`sail artisan make:model Task -mfs` でモデル・マイグレーション・ファクトリー・シーダーをまとめて作る。中間テーブルは `make:migration create_project_user_table` で別に作る。

[`create_tasks_table.php`](../php/database/migrations/2026_12_07_164654_create_tasks_table.php):

```php
Schema::create('tasks', function (Blueprint $table) {
    $table->id();
    $table->foreignId('project_id')->constrained()->cascadeOnDelete();
    $table->string('title');
    $table->text('body')->nullable();
    $table->enum('status', ['todo', 'doing', 'done'])->default('todo');
    $table->smallInteger('priority')->default(2);
    $table->timestamp('due_at')->nullable();
    $table->foreignId('assignee_id')->nullable()->constrained('users')->nullOnDelete();
    $table->foreignId('creator_id')->constrained('users')->cascadeOnDelete();
    $table->timestamps();
    $table->softDeletes();
    // ...
});
```

マイグレーションは無名クラスで `up()` と `down()` を持ち、`migrate:rollback` で戻せる。ファイルを置けば `migrate` が見つけて実行する。

### Laravel Go ではこう

[`2026_12_08_000003_create_tasks_table.go`](../go/database/migrations/2026_12_08_000003_create_tasks_table.go):

```go
func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("body").Nullable()
		table.Enum("status", "todo", "doing", "done").Default("todo")
		table.SmallInteger("priority").Default(2)
		table.Timestamp("due_at").Nullable()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("creator_id").References("users").CascadeOnDelete()
		table.Timestamps()
		table.SoftDeletes()
		// ...
	})
}
```

関数を書いたら [`migrations.go`](../go/database/migrations/migrations.go) の `migrations.All` に並べる。並べ忘れると実行されない（`make:migration` で作れば自動で追記される）。

### 違いと理由

- **スキーマビルダーはほぼ同じ書き方**。`Constrained()` が列名から参照先を推測するのも同じ。違うのは、別のテーブルを指すときに PHP は `constrained('users')`、Go は `References("users")` と書く点くらい
- **Go のマイグレーションには `down` がない**。前に進むだけで、戻すときは新しいマイグレーションを書く。開発中は `migrate:fresh` で作り直す
- **登録が明示的**。PHP はディレクトリを走査し、Go は `migrations.All` に書いた順に実行する（[00 章](00-overview.md)の「組み立てが明示的」と同じ理由）
- 中間テーブルには `id` を付けず、2 つのキーに一意インデックスを張った（両方の公式ドキュメントの例どおり）。`project_user` は「いつメンバーになったか」が意味を持つのでタイムスタンプを持たせ、`tag_task` には持たせていない

## モデル

### Laravel（PHP）ではこう

[`app/Models/Task.php`](../php/app/Models/Task.php):

```php
#[Fillable(['project_id', 'title', 'body', 'status', 'priority', 'due_at', 'assignee_id', 'creator_id'])]
class Task extends Model
{
    use HasFactory, SoftDeletes;

    protected $attributes = [
        'status' => 'todo',
        'priority' => 2,
    ];

    protected function casts(): array
    {
        return [
            'status' => TaskStatus::class,
            'priority' => TaskPriority::class,
            'due_at' => 'datetime',
        ];
    }
}
```

列はクラスに書かない。Eloquent は実行時にテーブルの行を `$attributes` 配列に入れ、`$task->title` のようなプロパティアクセスをその配列に振り分ける。そのため IDE や Larastan 向けに `@property` の docblock を書いておく（雛形の `User` と同じ）。一括代入してよい列は Laravel 13 の `#[Fillable]` 属性で指定する。

### Laravel Go ではこう

[`models/task.go`](../go/models/task.go):

```go
type Task struct {
	ID         int64      `json:"id"`
	ProjectID  int64      `json:"project_id"`
	Title      string     `json:"title"`
	Body       *string    `json:"body"`
	Status     TaskStatus `json:"status" db:",default"`
	Priority   Priority   `json:"priority" db:",default"`
	DueAt      *time.Time `json:"due_at"`
	AssigneeID *int64     `json:"assignee_id"`
	CreatorID  int64      `json:"creator_id"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
	// リレーションは後述
}
```

モデルはただの構造体で、基底の型を埋め込まない。列ごとにフィールドを書き、NULL になりうる列はポインタにする。テーブル名は型名をスネークケースにして複数形にしたもの（`Task` → `tasks`）、列名はフィールド名のスネークケース（`AssigneeID` → `assignee_id`）になる。

### 違いと理由

- **列の宣言**: PHP は列を書かず実行時に配列で持つ。Go は列をフィールドとして型付きで書く。存在しない列名をクエリに書くと、Go はクエリを組み立てた時点で panic して正しい列名を一覧する
- **DB の既定値**: Go は `db:",default"` を付けたフィールドがゼロ値なら INSERT から外し、DB が入れた値を読み戻す。Eloquent は INSERT 後に読み戻さないので、`create()` した直後の `$task->status` は `null` になる。そのため `$attributes` に同じ既定値を書いておくのが Laravel の普通のやり方（DB と二重に持つことになる）
- **一括代入の保護**: PHP は `#[Fillable]` で守る。Go はリクエストを専用のフォーム構造体に受けてから必要なフィールドだけモデルへ写す方針なので、モデル側に仕組みがない（[03 章](03-crud-and-policy.md#form-request--型付きバリデーション)・[04 章](04-tasks.md#作成更新のバリデーション)のバリデーションで扱う）
- **NULL 可の列**: PHP は `string|null` を docblock に書くだけ。Go は `*string` / `*time.Time` で型に出る

## enum（ステータス・優先度・役割）

### Laravel（PHP）ではこう

`sail artisan make:enum TaskStatus --string` で backed enum を作り、モデルの `casts()` に書く。

[`app/Enums/TaskStatus.php`](../php/app/Enums/TaskStatus.php)、[`app/Enums/TaskPriority.php`](../php/app/Enums/TaskPriority.php):

```php
enum TaskStatus: string
{
    case Todo = 'todo';
    case Doing = 'doing';
    case Done = 'done';
}

enum TaskPriority: int
{
    case Low = 1;
    case Medium = 2;
    case High = 3;
}
```

`$task->status` は `TaskStatus::Todo` のような enum のインスタンスになり、保存時は `'todo'` に戻る。DB にない値を読むと例外になる。

中間テーブルの `role` にも cast を効かせたいので、カスタムの中間テーブルモデル [`Membership`](../php/app/Models/Membership.php)（`make:model Membership --pivot`）を作り、リレーションに `->using(Membership::class)` を付けた。

### Laravel Go ではこう

[`models/task.go`](../go/models/task.go)、[`models/project.go`](../go/models/project.go):

```go
type TaskStatus string

const (
	StatusTodo  TaskStatus = "todo"
	StatusDoing TaskStatus = "doing"
	StatusDone  TaskStatus = "done"
)

type Priority int16

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 2
	PriorityHigh   Priority = 3
)
```

名前付きの string / 整数型と定数を置くだけで、そのまま列に読み書きできる。追加のメソッドは要らない。

### 違いと理由

- Go には enum 型がないので「型付き定数」になる。Go の型は**値を制限しない**（`TaskStatus("archived")` も作れるし、DB の値をそのまま読む）。値の制限はマイグレーションの `Enum`（PostgreSQL では CHECK 制約になる）と、後の章のバリデーションに任せる
- PHP の backed enum は `TaskStatus::from('archived')` で例外になるので、モデルを通る限り不正な値は入らない
- どちらも DB 側は `varchar` + CHECK 制約。`priority` は `smallint`

## リレーション

### Laravel（PHP）ではこう

リレーションはメソッドで書く。[`Project.php`](../php/app/Models/Project.php):

```php
public function owner(): BelongsTo
{
    return $this->belongsTo(User::class, 'owner_id');
}

public function members(): BelongsToMany
{
    return $this->belongsToMany(User::class)
        ->using(Membership::class)
        ->as('membership')
        ->withPivot('role')
        ->withTimestamps();
}

public function tasks(): HasMany
{
    return $this->hasMany(Task::class);
}
```

中間テーブルの列は `withPivot('role')` で読む。`->as('membership')` で `$member->membership->role` と読める（既定の名前は `pivot`）。

### Laravel Go ではこう

リレーションは `model` タグを付けたフィールドで書く。[`models/project.go`](../go/models/project.go):

```go
type Project struct {
	// 列...

	Owner   *User           `json:"owner,omitzero" model:"belongs_to"`
	Members []ProjectMember `json:"members,omitzero" model:"belongs_to_many"`
	Tasks   []Task          `json:"tasks,omitzero" model:"has_many,scope=Untrashed"`
	Tags    []Tag           `json:"tags,omitzero" model:"has_many"`

	TasksCount *int `json:"tasks_count,omitzero" model:"count"`
}

// Membership is a row of project_user: a user's role in a project.
type Membership struct {
	Role      ProjectRole `json:"role"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// ProjectMember is one of a project's members, with its row of project_user.
type ProjectMember struct {
	User
	Join Membership `json:"join" model:"join"`
}
```

`Owner` は `owner_id` を、`Assignee` は `assignee_id` を読む（フィールド名 + `_id`）。中間テーブルの列を読むには、関連モデルを埋め込んだ型（`ProjectMember`）を作り、中間テーブルの行を `model:"join"` のフィールドに持たせる。`CreatedAt` / `UpdatedAt` を書くと、`AttachWith` などが中間テーブルのタイムスタンプも入れる。

| やること | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 宣言 | メソッド（`belongsTo` / `hasMany` / `belongsToMany`） | フィールド + `model:"belongs_to"` などのタグ |
| 外部キー名を変える | `belongsTo(User::class, 'owner_id')` | フィールド名から推測（`Owner` → `owner_id`）。違う名前なら `foreign_key=` |
| 中間テーブルの列 | `withPivot('role')`、`$user->pivot->role` | 埋め込み型 + `model:"join"`、`member.Join.Role` |
| 中間テーブルに書く | `$project->members()->attach($id, ['role' => ...])` | `model.AttachWith(ctx, &project, "members", map[int64]db.Values{...})` |
| 関連の件数 | `withCount('tasks')` → `$project->tasks_count` | `WithCount("tasks")` → `TasksCount *int`（フィールドを用意しておく） |

## Eloquent はリレーションを読むと裏でクエリが走る。Laravel Go は走らない

この章でいちばん大きな違い。

### Laravel（PHP）ではこう

```php
$task = Task::find($id);
$task->project->name;            // ここで SELECT * FROM projects WHERE id = ? が走る（遅延読み込み）

$tasks = Task::all();
foreach ($tasks as $task) {
    echo $task->assignee?->name; // タスクの数だけクエリが走る（N+1）
}

$tasks = Task::with('assignee')->get(); // 2 クエリで済む（Eager Loading）
```

`$task->project` はプロパティに見えるが、未読み込みならその場でクエリを投げる。書くのは楽だが、ループの中で読むと気づかないうちに N+1 になる。[`TaskTest.php`](../php/tests/Feature/Models/TaskTest.php) の最初のテストで、`$found->project` を読んだだけでクエリが 1 本走ることを確かめている。

Laravel には `Model::preventLazyLoading()` で遅延読み込みを例外にする設定もあるが、既定では無効。このリポジトリの PHP 側は [05 章](05-relations-and-n-plus-1.md#laravelphp-読み忘れても裏でクエリが走る)で、本番以外では有効にした（2 件以上を返したクエリのモデルだけが対象なので、上の `Task::find($id)->project` は今も通る）。

### Laravel Go ではこう

```go
task, err := model.Find[models.Task](ctx, id)
task.Project // nil。クエリは走らない。task.Project.Name と読むと nil 参照で panic する

tasks, err := model.Query[models.Task]().With("assignee").Get(ctx) // 2 クエリ
for _, task := range tasks {
	if task.Assignee != nil {
		fmt.Println(task.Assignee.Name)
	}
}

comments, err := model.Related[models.Comment](&task, "comments").Latest("created_at").Get(ctx) // 明示的に取りにいく
```

リレーションのフィールドは、`With` / `model.Load` で読み込まない限り空のまま。どこで DB に問い合わせたかが、`ctx` を渡している呼び出しを見れば必ず分かる。[`models_test.go`](../go/tests/feature/models_test.go) の `TestTaskRelationshipsLoadWithEagerLoading` で、`With` なしのクエリではリレーションが空のままであることを確かめている。

### 違いと理由

- Go のフィールドアクセスは単なるメモリの読み出しで、PHP のマジックメソッド（`__get`）に当たる仕組みがない。DB への問い合わせには `context.Context` が要るが、フィールドを読むときには渡せない。だから Laravel Go は「読み込んだものだけが入っている」設計にして、N+1 を書けないようにしている
- 代わりに「読み込み忘れ」が起きる。`belongs_to` / `has_one` は nil 参照で panic、`has_many` は空として扱われ「コメント 0 件」と表示されてしまう。ページを作るときは、テストで中身まで確かめるのが大事
- PHP は「まず動く」を優先し、N+1 は `with()` を足して後から直す。Go は「最初に何を読むか決める」を強いる

## スコープ（よく使う絞り込み）

### Laravel（PHP）ではこう

Laravel 12 からの `#[Scope]` 属性を付けたメソッドがローカルスコープになる。[`Task.php`](../php/app/Models/Task.php):

```php
#[Scope]
protected function incomplete(Builder $query): void
{
    $query->where('status', '!=', TaskStatus::Done);
}

#[Scope]
protected function overdue(Builder $query): void
{
    $query->incomplete()->where('due_at', '<', now());
}
```

```php
$project->tasks()->overdue()->get();
Task::incomplete()->count();
```

### Laravel Go ではこう

ビルダーを受けてビルダーを返す普通の関数。[`models/task.go`](../go/models/task.go):

```go
func IncompleteTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNe("status", StatusDone)
}

func OverdueTasks(q *model.Builder[Task]) *model.Builder[Task] {
	return q.Scope(IncompleteTasks).WherePast("due_at")
}
```

```go
model.Related[models.Task](&project, "tasks").Scope(models.OverdueTasks).Get(ctx)
```

### 違いと理由

- PHP はメソッド名から `->overdue()` が生える（マジックメソッド）。Go は関数を `Scope(...)` に渡す。`models` パッケージの中で他のモデルと名前がぶつからないよう `IncompleteTasks` のように名前にモデルを入れた
- 「今」の扱い: PHP の `now()` はスコープを呼んだ時点の時刻。Go の `WherePast` はクエリを実行するときに `ctx` の時計から読む。どちらもテストで時間を進めれば（PHP `$this->travel(30)->days()`、Go `client.Travel(30 * 24 * time.Hour)`）期限切れの判定が変わる

## ソフトデリート

### Laravel（PHP）ではこう

モデルに `SoftDeletes` トレイトを付けるだけ。

```php
$task->delete();             // deleted_at に時刻を入れる（行は残る）
Task::all();                 // 削除済みは自動で除かれる（グローバルスコープ）
$project->tasks;             // リレーション経由でも除かれる
Task::onlyTrashed()->get();  // 削除済みだけ
$task->restore();
$task->forceDelete();        // 本当に消す
```

### Laravel Go ではこう

Laravel Go（v0.2.0）にはソフトデリートの仕組みがない。スキーマビルダーの `SoftDeletes()`（`deleted_at` 列を足すだけ）はあるが、モデル側でそれを解釈しない。グローバルスコープもない。そこで次のように組み立てた。

- 列: `DeletedAt *time.Time`
- 削除と復元: [`actions/tasks.go`](../go/actions/tasks.go) の `TrashTask` / `RestoreTask`（`model.Update` で `deleted_at` を書く）。`model.Delete` を呼ぶと行が本当に消える
- 絞り込み: スコープ `UntrashedTasks` / `TrashedTasks`
- リレーション経由で除く: リレーションの `scope=` オプションで、関連モデルのメソッド `Task.Untrashed` を指定する

```go
// models/project.go
Tasks []Task `json:"tasks,omitzero" model:"has_many,scope=Untrashed"`

// models/task.go
func (Task) Untrashed(q *model.Builder[Task]) *model.Builder[Task] {
	return UntrashedTasks(q)
}
```

`Project.Tasks`、`User.AssignedTasks`、`Tag.Tasks` に付けたので、`With("tasks")`、`model.Related(&project, "tasks")`、`WithCount("tasks")` はどれも削除済みを除く。

### 違いと理由

- **`model.Query[models.Task]()` から直接読むときは、自分で `.Scope(models.UntrashedTasks)` を付ける必要がある**。付け忘れると削除済みのタスクも返る。後の章でタスクを読むときは、なるべくプロジェクトから `model.Related(&project, "tasks")` でたどる（認可の面でもそのほうがよい）
- `Comment.Task`（`belongs_to`）にはスコープを付けていない。削除済みタスクのコメントからタスクを読めなくなると困る場面のほうが多いと考えた。Eloquent はここでもグローバルスコープが効き、`$comment->task` は `null` になる
- Laravel Go は「暗黙に条件が足される」仕組みを避けている（グローバルスコープがない）。何で絞り込んだかがクエリを書いた場所に必ず見える

## ファクトリーとシーダー

### Laravel（PHP）ではこう

ファクトリーはクラスで、`definition()` が列の配列を返す。親は `User::factory()` を値に入れておくと、作るときに一緒に作られる。状態はメソッドにする。[`TaskFactory.php`](../php/database/factories/TaskFactory.php)、[`ProjectFactory.php`](../php/database/factories/ProjectFactory.php):

```php
public function definition(): array
{
    return [
        'project_id' => Project::factory(),
        'title' => fake()->sentence(),
        'priority' => fake()->randomElement(TaskPriority::cases()),
        'due_at' => fake()->dateTimeBetween('+1 hour', '+2 weeks'),
        'creator_id' => User::factory(),
    ];
}

public function overdue(): static
{
    return $this->state(fn (array $attributes) => [
        'due_at' => fake()->dateTimeBetween('-1 week', '-1 hour'),
    ]);
}
```

```php
// ProjectFactory: 作ったらオーナーを owner としてメンバーに入れる
public function configure(): static
{
    return $this->afterCreating(function (Project $project) {
        $project->members()->attach($project->owner_id, ['role' => ProjectRole::Owner]);
    });
}
```

使い方:

```php
Task::factory()->for($project)->recycle($project)->overdue()->create();
Project::factory()->hasTags(2)->create();
Task::factory()->hasAttached($tag)->create();
Task::factory()->trashed()->create(); // SoftDeletes のモデルなら最初から使える
```

シーダーは [`DatabaseSeeder`](../php/database/seeders/DatabaseSeeder.php) がテストユーザーを作り、[`ProjectSeeder`](../php/database/seeders/ProjectSeeder.php) を呼ぶ。`make:model -mfs` で `TaskSeeder` などもできたが、データのつながり（どのプロジェクトのタスクに誰を担当させるか）を 1 か所で組みたかったので `ProjectSeeder` にまとめ、空のものは消した。

### Laravel Go ではこう

ファクトリーは `factory.New` に定義の関数を渡したパッケージ変数。親は `.For("project", Project)` でつなぐ。状態は普通の関数。[`database/factories/task.go`](../go/database/factories/task.go)、[`project.go`](../go/database/factories/project.go):

```go
var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title:    fake.Sentence(),
		Body:     new(fake.Paragraph()),
		Priority: fake.Pick(models.PriorityLow, models.PriorityMedium, models.PriorityHigh),
		DueAt:    new(fake.Future(14 * 24 * time.Hour)),
	}
}).For("project", Project).For("creator", User)

func Overdue(fake *factory.Faker, task *models.Task) {
	task.DueAt = new(fake.Past(7 * 24 * time.Hour))
}
```

```go
var Project = factory.New(func(fake *factory.Faker) models.Project {
	// ...
}).For("owner", User).AfterCreating(func(ctx context.Context, project *models.Project) error {
	return model.AttachWith(ctx, project, "members", map[int64]db.Values{
		project.OwnerID: {"role": models.RoleOwner},
	})
})
```

使い方（テストでは `client.Create`、シーダーでは `factories.X.Create(ctx)`）:

```go
client.Create(factories.Task.For("project", project).Recycle(project).State(factories.Overdue))
client.Create(factories.Project.Has("tags", 2, factories.Tag))
client.Create(factories.Task.Attach("tags", tag))
client.Create(factories.Task.State(factories.Trashed)) // 自前の状態
```

シーダーは [`seeders.go`](../go/database/seeders/seeders.go) の `All` に並べる。`database`（テストユーザー）の次に [`projects`](../go/database/seeders/projects.go) が動く。

| やること | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 定義 | `Factory` のサブクラスの `definition()` が配列を返す | `factory.New(func(fake) models.Task {...})` が構造体を返す |
| 親を一緒に作る | 値に `User::factory()` | `.For("creator", User)` |
| 状態 | `->overdue()`（メソッド） | `.State(factories.Overdue)`（関数） |
| 子を作る | `->has(Tag::factory()->count(2))` / `->hasTags(2)` | `.Has("tags", 2, factories.Tag)` |
| 多対多につなぐ | `->hasAttached($tag)` | `.Attach("tags", tag)` |
| 同じ親を使い回す | `->recycle($project)` | `.Recycle(project)` |
| 作った後の処理 | `configure()` で `afterCreating` | `.AfterCreating(func(ctx, *M) error)` |
| 連番で値を変える | `new Sequence(...)` | `.Sequence(func(fake, *M, i))` |
| フェイクデータ | `fake()`（Faker の全機能） | `*factory.Faker`（名前・文・数・時刻など必要なものだけ） |

### 違いと理由

- PHP は配列で列を返すので、列名の打ち間違いは実行時まで分からない。Go は構造体を返すので、フィールド名・型をコンパイラが確かめる
- 親や子の指定も、Go はリレーションの名前を文字列で渡す（`"project"`）。間違えると最初に使ったテストで panic し、正しい名前を教えてくれる
- Go のフェイクデータは時刻をアプリの時計から作る（`fake.Past` / `fake.Future`）ので、`client.Travel` した後に作っても「1 週間以内の過去」の意味が保たれる。PHP の `fake()->dateTimeBetween()` は Faker が実際の時計で計算するので、`$this->travel()` は効かない（`now()->subDay()` のように Carbon で書けば効く）
- Go のファクトリーは `model.Create` を通すので、DB の既定値（`status` の `todo`）が構造体に読み戻される。PHP のファクトリーは `$attributes` の既定値を使う

## 確かめ方

ブラウザを使わずに、シードしたデータを読む。

```sh
# Go: テストがシーダーを流してリレーションとスコープを確かめる
cd go && go run . migrate:fresh && go run . db:seed
go test ./tests/feature -run 'Seeders|Task|Project|Tag' -v

# PHP: tinker で読む（リポジトリのルートから）
cd ../php && ./vendor/bin/sail artisan migrate:fresh --seed
./vendor/bin/sail artisan tinker --execute 'dump(App\Models\Task::overdue()->count());'
```

## 読むファイル

- Go: [`go/models/`](../go/models/)（`project.go`、`task.go`、`comment.go`、`tag.go`、`user.go`）、[`go/database/migrations/`](../go/database/migrations/)、[`go/database/factories/`](../go/database/factories/)、[`go/database/seeders/projects.go`](../go/database/seeders/projects.go)、[`go/actions/tasks.go`](../go/actions/tasks.go)、[`go/tests/feature/models_test.go`](../go/tests/feature/models_test.go)
- PHP: [`php/app/Models/`](../php/app/Models/)、[`php/app/Enums/`](../php/app/Enums/)、[`php/database/migrations/`](../php/database/migrations/)、[`php/database/factories/`](../php/database/factories/)、[`php/database/seeders/ProjectSeeder.php`](../php/database/seeders/ProjectSeeder.php)、[`php/tests/Feature/Models/`](../php/tests/Feature/Models/)、[`php/tests/Feature/DatabaseSeederTest.php`](../php/tests/Feature/DatabaseSeederTest.php)
- Laravel Go の同梱ドキュメント: `models.md`、`model-relationships.md`、`migrations.md`、`schema.md`、`factories.md`、`seeding.md`
