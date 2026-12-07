# 11. 週次レポート: Laravel Go の Workflow と PHP のジョブバッチ

## やりたいこと

- 毎週月曜 08:00（UTC）に、プロジェクトごとの週次レポートを作って**プロジェクトの owner に 1 通ずつ**メールする
- 中身は 3 つ
  - **完了数**: 先週（月曜 0:00 から次の月曜 0:00 まで、UTC）に完了したタスクの数
  - **期限切れ**: 集計した時点で期限を過ぎている未完了タスクの数
  - **担当者ごとの件数**: 集計した時点の未完了タスクを担当者ごとに数えたもの。多い順、同数なら名前順、担当者なしは最後に「Unassigned」
- ゴミ箱のタスクは数えない
- 処理は「集計 → レポート作成 → 送信」の段階に分ける。プロジェクトごとの集計は並行に行う
- 途中で落ちても、**送り終わったメールを送り直さずに**続きから再開できるようにする

```
schedule:run（月曜 08:00）→ reports:weekly
  Go:  workflow.StartOnce → [aggregate（task.Map で並行）] → [build reports] → [send report for project N] × プロジェクト数
  PHP: Bus::batch([AggregateWeeklyReport × プロジェクト数]) → then → DeliverWeeklyReports → WeeklyReportReady × プロジェクト数
```

### 完了した日時を持たせた（`completed_at`）

「先週に完了した数」を数えるには、いつ完了したかが要る。これまでのタスクには `status` しかなかったので、両方に `tasks.completed_at`（nullable）を足した。

- ステータスが `done` になったときに今の時刻を入れ、`done` から戻したら `null` にする。`done` のまま他の項目を変えても変わらない
- `updated_at` で代わりにしなかったのは、完了後にタイトルを直すだけで「今週完了した」扱いになってしまうため
- 足す前に完了していたタスクは `completed_at` が `null` のままなので、週次レポートの完了数には入らない（データの移行はしていない）

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| マイグレーション | [`2026_12_07_194140_add_completed_at_to_tasks_table.php`](../php/database/migrations/2026_12_07_194140_add_completed_at_to_tasks_table.php) | [`2026_12_08_000010_add_completed_at_to_tasks_table.go`](../go/database/migrations/2026_12_08_000010_add_completed_at_to_tasks_table.go) |
| 入れる場所 | モデルの `saving` イベント（[`app/Models/Task.php`](../php/app/Models/Task.php)） | モデルのフック `Creating` / `Updating`（[`models/task.go`](../go/models/task.go)） |

どちらも、画面と API のどちらから保存しても通るモデルの層に置いた。書き込む側が `completed_at` を自分で指定したとき（テストのファクトリーなど）はそれを残す。

```php
// php/app/Models/Task.php
static::saving(function (Task $task) {
    if ($task->isDirty('status') && ! $task->isDirty('completed_at')) {
        $task->completed_at = $task->status === TaskStatus::Done ? now() : null;
    }
});
```

```go
// go/models/task.go
func (t *Task) Creating(ctx context.Context) error {
	if t.Status == StatusDone && t.CompletedAt == nil {
		t.CompletedAt = new(date.Now(ctx))
	}

	return nil
}

func (t *Task) Updating(ctx context.Context, values db.Values) error {
	status, changed := values["status"]
	if _, set := values["completed_at"]; !changed || set {
		return nil
	}

	switch {
	case fmt.Sprint(status) == string(StatusDone):
		values["completed_at"] = date.Now(ctx)
	case t.Status == StatusDone:
		values["completed_at"] = nil
	}

	return nil
}
```

- Laravel Go のフックは、モデルにメソッドを生やすだけで動く（`models.md#hooks`）。登録は要らない。`Updating` が受け取る `values` は、`validation.Sometimes` をほどき、**今の値から変わった列だけ**に絞った後のもの。だから `values["status"]` があれば「ステータスが変わった」と読める。フックの中で `values` に足した列も同じ UPDATE で書かれる
- `Updating` の時点でモデル（`t`）はまだ古い値を持っている。新しい値は `values` から読む（PHP の `saving` では `$task` がもう新しい値で、古い値は `getOriginal()`）
- `model.InsertMany` / `model.Upsert` はフックを通らない（PHP の `Task::insert()` / `upsert()` がイベントを通らないのと同じ）。今のアプリでタスクをこの 2 つで書くところはない

## Laravel（PHP）ではこう

### ジョブバッチ（`Bus::batch`）を選んだ

PHP で「複数の段階を持つ処理」を組む道具は 2 つある。

- **`Bus::chain([...])`**: ジョブを順番に 1 つずつ動かす。前のジョブが失敗したら後ろは動かない
- **`Bus::batch([...])`**: ジョブをまとめてキューに積み、ワーカーの数だけ**並行に**動かす。全部終わったら `then`、失敗があれば `catch`、成功・失敗に関わらず最後に `finally` を呼ぶ

プロジェクトごとの集計はお互いに関係がないので並行に動かせる。送信は「全プロジェクトの集計が終わってから」にしたい。この形がそのまま `batch` + `then` なので、**バッチを選んだ**。`chain` だとプロジェクト 1 件ずつ順番に数えることになり、ワーカーを増やしても速くならない。

[`app/Console/Commands/SendWeeklyReports.php`](../php/app/Console/Commands/SendWeeklyReports.php):

```php
#[Signature('reports:weekly')]
#[Description("Email each project's owner a report of the past week")]
class SendWeeklyReports extends Command
{
    public function handle(): int
    {
        $until = now()->toImmutable()->startOfDay();
        $since = $until->subWeek();

        $jobs = Project::query()
            ->orderBy('id')
            ->pluck('id')
            ->map(fn (int $id) => new AggregateWeeklyReport($id, $since, $until));

        $batch = Bus::batch($jobs)
            ->name("Weekly report until {$until->toDateString()}")
            ->allowFailures()
            ->then(static function () use ($until) {
                DeliverWeeklyReports::dispatch($until);
            })
            ->dispatch();

        $this->info("Dispatched the weekly report until {$until->toDateString()} as batch {$batch->id}.");

        return self::SUCCESS;
    }
}
```

- バッチの状態（全体の数・残り・失敗した数・失敗したジョブの ID）は `job_batches` テーブルに入る。雛形のマイグレーション `0001_01_01_000002_create_jobs_table.php` に最初から入っている
- `then` のクロージャはシリアライズして `job_batches` に保存され、最後のジョブを処理したワーカーが呼ぶ。`$this`（コマンド）を抱えないように `static function` にし、使う値は `use ($until)` で渡す
- **`allowFailures()` を付けた。** 付けないと、1 件目の失敗でバッチが取り消され（`cancelled`）、まだ動いていないジョブは `$this->batch()->cancelled()` を見て何もせずに終わる。付けると他のプロジェクトの集計は最後まで動く。どちらでも、失敗したジョブが残っている間は `then` は呼ばれない
- 送信は `then` の中で直接メールせず、`DeliverWeeklyReports` ジョブを積むだけにした。`then` の中身は画面にもテストにも出しにくいので、処理はジョブにしてそちらをテストする

### 段階の間の値は DB に置く

PHP のジョブは戻り値を返せない。集計の結果を送信の段階に渡すには、どこかに保存する必要がある。今回は `weekly_reports` テーブルを足し、プロジェクトと週ごとに 1 行を保存した（[`app/Models/WeeklyReport.php`](../php/app/Models/WeeklyReport.php)、`project_id` と `period_end` で一意）。

[`app/Jobs/AggregateWeeklyReport.php`](../php/app/Jobs/AggregateWeeklyReport.php)（`sail artisan make:job AggregateWeeklyReport --batched` で作った）:

```php
#[Tries(3)]
#[Backoff(10, 60)]
class AggregateWeeklyReport implements ShouldQueue
{
    use Batchable, Queueable;

    public function __construct(
        public int $projectId,
        public CarbonImmutable $since,
        public CarbonImmutable $until,
    ) {}

    public function handle(): void
    {
        if ($this->batch()?->cancelled()) {
            return;
        }

        $project = Project::find($this->projectId);
        if ($project === null) {
            return;
        }

        WeeklyReport::updateOrCreate(
            ['project_id' => $project->id, 'period_end' => $this->until],
            [
                'period_start' => $this->since,
                'completed_count' => $project->tasks()
                    ->where('status', TaskStatus::Done)
                    ->where('completed_at', '>=', $this->since)
                    ->where('completed_at', '<', $this->until)
                    ->count(),
                'overdue_count' => $project->tasks()->overdue()->count(),
                'open_by_assignee' => $this->openByAssignee($project),
            ],
        );
    }
}
```

- `--batched` を付けると `Batchable` トレイトと `cancelled()` の確かめが入った雛形になる
- モデルではなくプロジェクトの ID を持たせた。モデルを持たせると（`SerializesModels`）、バッチが待っている間にプロジェクトが削除されたとき、ジョブが `ModelNotFoundException` で失敗してバッチの `then` が呼ばれなくなる。ID なら「無ければ何もしない」で成功扱いにできる
- `updateOrCreate` なので、同じ週をもう一度集計しても行は増えず、上書きになる
- 担当者ごとの件数は `groupBy('assignee_id')` で数え、名前は `User::whereIn(...)->pluck('name', 'id')` の 1 クエリで引く（N+1 にしない、[05 章](05-relations-and-n-plus-1.md)）

[`app/Jobs/DeliverWeeklyReports.php`](../php/app/Jobs/DeliverWeeklyReports.php) は、その週の `WeeklyReport` を `with('project.owner')` 付きで読み、owner に `WeeklyReportReady` 通知を 1 件ずつ送る。通知は `ShouldQueue` なので、1 通 1 ジョブになる。

```php
WeeklyReport::query()
    ->where('period_end', $this->until)
    ->with('project.owner')
    ->orderBy('project_id')
    ->each(function (WeeklyReport $report) {
        $report->project->owner->notify(new WeeklyReportReady($report));
    });
```

### 失敗したジョブの扱い

- ジョブも通知も `#[Tries(3)]` `#[Backoff(10, 60)]`: 3 回まで、10 秒後・60 秒後に試し直す（Laravel Go の Workflow のステップの既定とそろえた）
- 3 回とも失敗すると、ワーカーがジョブを `failed_jobs` テーブルに移し、クラスの **`failed()` メソッド**を呼ぶ。`AggregateWeeklyReport::failed()` と `WeeklyReportReady::failed()` はログに残すだけにした
- 失敗したジョブは `php artisan queue:retry <id>`（全部なら `queue:retry all`）でキューに戻す。バッチの中のジョブなら `queue:retry-batch <batch id>` でそのバッチの失敗分だけを戻せる
- **集計のジョブが失敗した場合**: `allowFailures()` なので他のプロジェクトの集計は進むが、`then` は呼ばれず、どのレポートも送られない。原因を直して `queue:retry-batch` で失敗したジョブを戻し、それが成功して残りが 0 件になった時点で `then` が呼ばれて送信に進む（`Illuminate\Bus\Batch::recordSuccessfulJob` を読むと、失敗したジョブも「残り」に数えたままにしている）
- **送信（通知）が失敗した場合**: 通知は 1 通ずつ別のジョブなので、失敗した 1 通だけが `failed_jobs` に残る。他の owner には届いている。`queue:retry` で戻すと、その 1 通だけが送られる
- `queue:prune-batches` を毎日スケジュールして、古い `job_batches` の行を消す（Laravel のドキュメントの推奨）

## Laravel Go ではこう

### Workflow（durable な処理）

Laravel Go には、PHP にない **Workflow** がある（`workflows.md`）。複数の段階を持つ処理を **1 つの Go のメソッド**として書き、各段階（ステップ）の戻り値をフレームワークが保存する。途中で落ちても、次に動いたときは保存済みのステップを飛ばして続きから進む。

[`workflows/weekly_report.go`](../go/workflows/weekly_report.go):

```go
type WeeklyReport struct {
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
}

func (WeeklyReport) WorkflowName() string {
	return "reports.weekly"
}

func (w WeeklyReport) Handle(run *workflow.Run) (int, error) {
	stats, err := run.Step("aggregate", w.aggregate)
	if err != nil {
		return 0, err
	}

	reports, err := run.Step("build reports", w.buildReports(stats))
	if err != nil {
		return 0, err
	}

	var failed []error
	for _, report := range reports {
		name := fmt.Sprintf("send report for project %d", report.ProjectID)
		err := run.Do(name, sendReport(report))
		if _, ok := errors.AsType[*workflow.StepFailedError](err); ok {
			failed = append(failed, err)
			continue
		}
		if err != nil {
			return 0, err
		}
	}

	return len(reports) - len(failed), errors.Join(failed...)
}
```

- Workflow は構造体で、フィールドが入力。開始したときに JSON にして保存し、毎回そこから復元する。だから `json` タグを付け、ID や時刻のような値だけを持たせる
- `run.Step(name, fn)` は `fn` を 1 回だけ動かし、戻り値を JSON にして**ステップの名前で**保存する。次に `Handle` が上から動いたときは、保存した値を返すだけで `fn` は呼ばない。`run.Do` は戻り値のない（error だけの）ステップ
- 戻り値（ここでは送ったレポートの数）が run の出力になり、`workflow:show` で見える
- `WorkflowName` で名前を固定した。既定はパッケージのパスと型名（`app/workflows.WeeklyReport`）で、型を動かすと実行中の run が迷子になるため（ドキュメントの推奨）

3 つの段階:

1. **`aggregate`**: 全プロジェクトの ID を読み、`task.Map` でプロジェクトごとの数を**並行に**数える（下の「Go の並行処理」）。戻り値は `[]ProjectStats`（担当者は ID のまま）
2. **`build reports`**: プロジェクト名・owner・担当者の名前を 2 クエリで引き、メールにそのまま渡せる `[]mails.WeeklyReport` にする。名前が JSON で保存されるので、送信のステップは集計し直さない
3. **`send report for project N`**: プロジェクトごとに 1 ステップ。owner を DB から読み直し、`mail.To(&owner).Send(ctx, report)` で**その場で送る**（キューに積まない）。ステップが成功した＝送れた、になるので、再開したときに送ったものを送り直さない
   - 1 つの送信が試し直しを使い切っても、すぐには run を失敗させず、**残りのプロジェクトを送ってから**まとめて失敗にする。1 人の owner のアドレスが壊れているだけで、他の全員にレポートが届かなくなるのを避けるため（PHP の「1 通 1 ジョブ」と同じ振る舞いにそろえた）
   - 試し直しを使い切ったステップは、以後の進行でも毎回同じ `*workflow.StepFailedError` を返す（`workflows.md#permanent-step-failures`）。だから `errors.AsType` で見分けて `continue` しても、`Handle` が通る道は毎回同じになる
   - レポートを作った後に owner（とそのプロジェクト）が削除されていたら、送らずにステップを成功にする。失敗にすると `workflow:retry` しても直らないため

### `Handle` の決まりごと

`Handle` は進むたびに上から何度も動くので、同じところでは同じ道を通らなければならない（`workflows.md#rules-for-handle`）。

- **DB や時刻を読むのはステップの中だけ。** `Handle` の中で直接クエリを書くと、次に動いたときに違う結果になりうる。今回も「今」を読む期限切れの判定は `aggregate` ステップの中
- ステップ名は run の中で一意。ループで回すときはキー（ここではプロジェクト ID）を名前に入れる
- ステップの戻り値は毎回（最初の 1 回も）JSON を通る。だから `mails.WeeklyReport` はモデルではなく素の値（`json` タグ付き）にした
- ステップは「やり終わったが結果を保存する前にワーカーが落ちた」ときにもう一度動く。メールの送信は「まれに 2 通になりうる」。決済のように 2 回が困るものは `workflow.CurrentStep(ctx).Key` を冪等キーにする（今回はしていない）

### 始め方と登録

[`commands/send_weekly_reports.go`](../go/commands/send_weekly_reports.go) が run を始める。

```go
func (*SendWeeklyReports) Run(ctx context.Context, c *console.Console) error {
	until := date.Now(ctx).UTC().Truncate(24 * time.Hour)
	report := workflows.WeeklyReport{Since: until.AddDate(0, 0, -7), Until: until}

	started, err := workflow.StartOnce(ctx, "reports.weekly."+until.Format(time.DateOnly), report)
	if err != nil {
		return err
	}
	if started.Outcome == workflow.StartedExisting {
		c.Successf("The weekly report until %s is already running as %s.", until.Format(time.DateOnly), started.ID)
		return nil
	}

	c.Successf("Started the weekly report until %s as %s.", until.Format(time.DateOnly), started.ID)

	return nil
}
```

- `workflow.Start` は run を保存して最初の 1 歩をキューに積み、run の ID を返す。`StartOnce` はキー付きで、同じキーの run が**まだ終わっていなければ**新しく始めない（終わった後に同じキーで呼ぶと、もう一度始まる）
- Workflow は自動では見つからない。[`workflows/workflows.go`](../go/workflows/workflows.go) の `All` に書き、[`bootstrap/app.go`](../go/bootstrap/app.go) の `Workflows: workflows.All` で渡す。忘れるとワーカーが run を進められない
- run は DB の 5 つのテーブル（`workflow_runs` `workflow_steps` `workflow_waits` `workflow_resumes` `workflow_attributes`）に入る。雛形には無いので、マイグレーション [`2026_12_08_000009_create_workflow_tables.go`](../go/database/migrations/2026_12_08_000009_create_workflow_tables.go) で `workflow.CreateTables(ctx)` を呼ぶ
- run の 1 歩はキューのジョブとして動く。新しいプロセスは要らず、いつものワーカー（`queue:work`）が進める
- [`commands/schedule.go`](../go/commands/schedule.go) に `workflow:recover`（5 分ごと。ワーカーが落ちて起こし役のジョブが消えた run を拾い直す）と `workflow:prune`（毎日。終わって 24 時間たった run を消す）も入れた。ドキュメントの推奨

### 失敗したときの振る舞い

- ステップは既定で **3 回**まで試す。2 回目は 10 秒後、3 回目は 1 分後。待っている間 run は止まり（ワーカーを占有しない）、時間になるとキューのジョブが起こす
- 3 回とも失敗したステップがあると、残りのプロジェクトを送り終えてから run が `failed` になる。試し直しを待っている間は run 全体が止まるので、後ろのプロジェクトの送信はその分（最大 1 分 10 秒ほど）遅れる。`workflow:show <id>` で、どのステップが何回失敗したか、最後のエラーが見える
- `workflow:retry <id>` で、**失敗したステップから**やり直す。それより前のステップは保存した結果をそのまま使うので、集計し直さず、送り終わったメールも送らない
- 途中でワーカーが落ちても同じ。手で確かめたとき（下の「動かし方」）は、2 つ目のプロジェクトの送信が失敗して待っている間にワーカーを kill し、メールアドレスを直してワーカーを起動し直すと、そのステップから再開して、1 つ目のプロジェクトには 1 通しか届かなかった

## Go の並行処理（`task` パッケージ）と PHP のキュー

### `aggregate` ステップの中

```go
func (w WeeklyReport) aggregate(ctx context.Context) ([]ProjectStats, error) {
	projectIDs, err := model.Query[models.Project]().OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}

	return task.Map(ctx, projectIDs, aggregateConcurrency, w.statsFor)
}

func (w WeeklyReport) statsFor(ctx context.Context, projectID int64) (ProjectStats, error) {
	tasks := model.Query[models.Task]().Scope(models.UntrashedTasks).WhereEq("project_id", projectID)
	stats := ProjectStats{ProjectID: projectID}

	err := task.Run(ctx,
		func(ctx context.Context) (err error) { /* 先週の完了数 */ },
		func(ctx context.Context) (err error) { /* 期限切れ（OverdueTasks） */ },
		func(ctx context.Context) (err error) { /* 担当者ごと（GroupBy("assignee_id")） */ },
	)

	return stats, err
}
```

- `task.Map(ctx, items, n, fn)`: 項目ごとに `fn` を呼ぶ。同時に動くのは `n` 個まで（ここでは 3。1 プロジェクトが 3 クエリを同時に投げるので、最大 9 本。接続プールの既定 10 本を使い切らないため、`database.md`）。結果は**項目の順番で**返る
- `task.Run(ctx, fns...)`: 関数を同時に動かして全部を待つ。1 プロジェクトの 3 つの数を同時に数えている
- どれかが失敗すると、他の関数の `ctx` が終わり（実行中のクエリも止まる）、その error が返る。goroutine の panic もエラーとして返ってくる（素の `go` 文だとプロセスごと落ちる）。ドキュメントは素の `go` 文より `task` パッケージを勧めている
- 関数に渡る `ctx` はアプリ（DB・設定・時計）を持っているので、ハンドラーと同じようにクエリが書ける
- テストは `RefreshDatabase` のトランザクションの中で動く。トランザクションは 1 本の接続なので、並行のクエリは順番待ちになるが、結果は本番と同じ（`tasks.md#tasks-in-a-transaction`）

### PHP との考え方の違い

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 1 つのリクエスト・ジョブの中で並行に | できない（PHP のプロセスは 1 本の流れ。`Concurrency` ファサードは別プロセスを起こす） | `task.Run` / `task.Map` / `task.Both` / `task.Go` で goroutine を使う |
| 並行に動かす単位 | キューのジョブ。並行の度合いはワーカーの数 | goroutine（同じプロセスの中）。度合いは `task.Map` の `n` |
| 失敗したら | ジョブごとに試し直し、`failed_jobs` に残る | `task` は試し直さない。外側（Workflow のステップやジョブ）が試し直す |
| プロセスが落ちたら | キューに残っているジョブは別のワーカーが拾う | 実行中の goroutine の仕事は消える。残したいなら Workflow のステップかジョブにする |

- PHP では「並行に動かしたい」＝「ジョブに分けてキューに積み、ワーカーを増やす」になる。今回の `Bus::batch` もそれ。ジョブ同士はメモリを共有しないので、結果は DB（`weekly_reports`）に書いて渡す
- Go では同じプロセスの中で goroutine を使える。DB に書かずに、関数の戻り値として結果を集められる。ただし goroutine は**落ちたら消える**ので、残したい区切りは Workflow のステップにする。今回は「集計を 1 ステップ」にしたので、集計の途中で落ちたら集計をまるごとやり直す（数えるだけなので困らない）
- `aggregate` を `task.Map` ではなく Workflow の `run.Go`（並行のステップ）で書くこともできる。プロジェクトごとに 1 ステップになり、失敗したプロジェクトだけ数え直せるが、プロジェクトの数だけステップの行が増える。数えるだけなら 1 ステップで十分と判断した
- プロジェクトが多くて 1 台では足りないなら、ステップの中で `queue.NewBatch(...)` を積み、`Then` で run を `Resume` する形にする（`workflows.md#parallel-steps`）。Laravel Go にもジョブバッチがあり、PHP の `Bus::batch` と同じ役割

### `r.Background` は今回使わない

`r.Background(fn)` は、レスポンスを返した後にハンドラーの外で `fn` を動かす（`tasks.md#background-work`）。PHP でいえば「`dispatch(...)->afterResponse()`」に近いが、キューを通らないので**失敗しても試し直さず、プロセスが落ちれば消える**。ドキュメントにも「キューの代わりではない。決済やレシートの送信のように必ず成功させたいものはジョブにする」とある。週次レポートはリクエストから始まるものではなく、届かないと困るので、Workflow にした。

## 違いと理由

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 段階を書く道具 | `Bus::chain` / `Bus::batch`（ジョブを組み合わせる） | `workflow.Run` の `run.Step` / `run.Do`（1 つのメソッドに順に書く） |
| 段階の間の値 | 自分で保存する（`weekly_reports` テーブル） | ステップの戻り値をフレームワークが保存する |
| 並行 | バッチのジョブを複数のワーカーが動かす | ステップの中で `task.Map`（または `run.Go`、大きければジョブバッチ） |
| 段階の順番の表し方 | `then` のクロージャで次のジョブを積む | Go のコードの順番そのまま（`if err != nil` も普通に書ける） |
| 試し直し | ジョブごとに `#[Tries]` `#[Backoff]` | ステップごとに既定 3 回（`workflow.Tries` / `workflow.Backoff` で変更） |
| 失敗したら | ジョブが `failed_jobs` に入り `failed()` が呼ばれる。`queue:retry` / `queue:retry-batch` | run が `failed` になり `Failed()`（あれば）が呼ばれる。`workflow:retry` で失敗したステップから |
| 再開したとき | 失敗したジョブだけが動く。どこまで済んだかは、ジョブの分け方と DB の状態で決まる | 保存済みのステップは飛ばす。どこまで済んだかはフレームワークが知っている |
| 二重に始めない | 何もしていない（同じ週をもう一度動かすと `weekly_reports` は上書き、メールはもう一度） | `workflow.StartOnce` のキー（実行中だけ効く） |
| 状態を見る | `job_batches` の行、`Bus::findBatch($id)`、Horizon | `workflow:list` / `workflow:show` / `workflow.Find` |
| 待つ（数日寝る・外部の返事を待つ） | 遅延ジョブを積み直す、状態の列を自分で持つ | `run.Sleep` / `run.WaitFor`（今回は使っていない） |

- **Workflow は「どこまで済んだか」をフレームワークが持つ。** PHP では、それをジョブの分け方（1 通 1 ジョブ）と DB の行（`weekly_reports`）で自分で設計する。今回の PHP も「送信は 1 通 1 ジョブ」にしたので、失敗した 1 通だけを戻せる。もし `DeliverWeeklyReports` の中でメールを直接（キューを通さずに）全員へ送っていたら、途中で失敗したジョブを retry すると最初から全員に送り直してしまう
- **PHP のバッチは「並行に動かして、全部終わったら次」が得意。** Workflow で同じことをするなら、ステップの中で `task.Map`（1 台の中で並行）か、ジョブバッチ + `Resume`（ワーカー全体で並行）を自分で選ぶ
- Workflow のステップの中では、メールを `Queue` ではなく `Send` で送った。`Queue` だと「キューに積めた」時点でステップが成功になり、送信の失敗は別のジョブの話になってしまう。ステップの試し直しに乗せたいので `Send` にした
- PHP の通知はワーカーが送るときに `WeeklyReport` を DB から読み直す（`SerializesModels`）。Go のメールはステップの戻り値（JSON）から作る。どちらも集計した時点の数が届く

## テスト

### Laravel（PHP）

[`tests/Feature/WeeklyReportTest.php`](../php/tests/Feature/WeeklyReportTest.php):

- 集計: `(new AggregateWeeklyReport($project->id, $since, $until))->handle()` を直接呼び、`WeeklyReport` の行を見る。週の始まりちょうどは入る・終わりちょうどは入らない・ゴミ箱と他のプロジェクトは数えない、担当者ごとは「多い順、担当者なしは最後」
- 同じ週をもう一度集計すると行は増えず上書き
- `withFakeBatch()` で取り消されたバッチを渡すと何もしない。待っている間に消えたプロジェクトは飛ばす
- コマンド: `Bus::fake()` → `Bus::assertBatched(fn (PendingBatch $batch) => ...)` でジョブの数・順番・期間・`allowsFailures()` を見る
- 全体: `Notification::fake()` だけ入れ、キューは `sync` のまま `reports:weekly` を動かすと、バッチ → `then` → `DeliverWeeklyReports` まで同じプロセスで進み、owner ごとに `WeeklyReportReady` が届く
- メールの本文: フェイクなし（`array` メーラー）で件名・期間・数・「Unassigned」・プロジェクトの URL
- **途中で失敗したとき**: `config(['queue.default' => 'database'])` にして、テストの中で `queue:work --stop-when-empty --sleep=0` を動かす。owner のメールアドレスを壊しておくと、その 1 通だけが失敗し、`travel(10)->seconds()` / `travel(60)->seconds()` で試し直しても失敗して `failed_jobs` に 1 行、`failed()` がログに残る。アドレスを直して `queue:retry all` → もう一度ワーカーを動かすと、その 1 通だけが届く（もう 1 人には 1 通のまま）
  - `--sleep=0` を付けないと、キューが空になるたびにワーカーが 3 秒寝てから止まる
  - `travel()` はデータベースキューの「いつから拾えるか」にも効く
- `completed_at` はステータスを `done` にすると入り、他の項目を変えても変わらず、戻すと消える
- スケジュールは `app(Schedule::class)->events()` で `0 8 * * 1` と `onOneServer`

### Laravel Go

[`tests/feature/weekly_reports_test.go`](../go/tests/feature/weekly_reports_test.go):

- テストでは Workflow の保存先が自動で `memory` になり、キューは `sync`。テーブルもワーカーも要らない
- `workflowtest.Start(client, workflows.WeeklyReport{...})` で run を始め、終わるか止まるまで進める。`AssertCompletedWith(2)`（出力）、`AssertStepTries("aggregate", 1)` が使える
- `mailtest.New(client)` → `emails.AssertSent(func(m mails.WeeklyReport, email *mail.Email) bool {...})` で、owner ごとの 1 通と数・本文を見る（ステップの中で `Send` しているので `AssertQueued` ではない）
- **途中で失敗したとき**: owner のメールアドレスを壊すと、そのプロジェクトの送信ステップが失敗して `AssertRetrying("send report for project N")`。アドレスを直し、`client.Travel(10 * time.Second)` → `run.Advance()` で完了し、`AssertStepTries` で「集計と他のプロジェクトの送信は 1 回、失敗したものだけ 2 回」、メールは合わせて 2 通
- 失敗するプロジェクトを先（ID が小さい方）にして 3 回とも失敗させると、後ろのプロジェクトには送ってから `AssertFailedWith("isn't a valid email address")`。直してから `client.Command("workflow:retry " + id)` → `run.Advance()` で完了し、送り直しはない
- コマンド: `workflowtest.New(client)`（開始をフェイク）→ `started.AssertStarted(func(w workflows.WeeklyReport) bool {...})` で期間を見る
- `workflowtest.WithStep("build reports", ...)` で存在しない owner のレポートを渡すと、送らずに完了する
- `completed_at` は画面の PATCH で入る・残る・消える、作るときに `done` なら入る

## 動かし方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go
go run . migrate                  # workflow のテーブルと completed_at
go test ./tests/feature -run 'Weekly|Retried|FailedRun|CommandStartsTheReport|Stamp|CreatedAsDone|WithoutTasks'
go run . reports:weekly           # run を始める（進めるのはワーカー）
go run . queue:work               # 別のターミナルで。laravel dev でも動く
go run . workflow:list
go run . workflow:show <id>       # ステップごとの状態・回数・エラー
go run . workflow:retry <id>      # 失敗した run を失敗したステップから

# PHP
cd php
./vendor/bin/sail artisan migrate
./vendor/bin/sail artisan test --filter=WeeklyReport
./vendor/bin/sail artisan reports:weekly
./vendor/bin/sail artisan queue:work      # Mailpit（http://localhost:8025）に届く
./vendor/bin/sail artisan queue:failed    # 失敗したジョブ
./vendor/bin/sail artisan queue:retry all
```

手で確かめたこと（Go）: owner のメールアドレスが壊れたプロジェクトを含めて `reports:weekly` → ワーカーを起動すると、`workflow:show` で壊れたプロジェクトの送信ステップが `pending`（試し直し待ち）とエラーを表示した。ここでワーカーを kill し、アドレスを直してからワーカーを起動し直すと、run は `completed` になり、そのステップだけが 2 回目で成功した。ワーカーのログ（メーラーが log）には各プロジェクトのレポートがちょうど 1 通ずつ出ていた。

## 読むファイル

- Go: [`workflows/weekly_report.go`](../go/workflows/weekly_report.go)、[`workflows/workflows.go`](../go/workflows/workflows.go)、[`commands/send_weekly_reports.go`](../go/commands/send_weekly_reports.go)、[`commands/schedule.go`](../go/commands/schedule.go)、[`bootstrap/app.go`](../go/bootstrap/app.go)、[`mails/weekly_report.go`](../go/mails/weekly_report.go)、[`resources/views/mails/weekly-report.html`](../go/resources/views/mails/weekly-report.html)、[`models/task.go`](../go/models/task.go)、[`database/migrations/2026_12_08_000009_create_workflow_tables.go`](../go/database/migrations/2026_12_08_000009_create_workflow_tables.go)、[`tests/feature/weekly_reports_test.go`](../go/tests/feature/weekly_reports_test.go)
- PHP: [`app/Console/Commands/SendWeeklyReports.php`](../php/app/Console/Commands/SendWeeklyReports.php)、[`app/Jobs/AggregateWeeklyReport.php`](../php/app/Jobs/AggregateWeeklyReport.php)、[`app/Jobs/DeliverWeeklyReports.php`](../php/app/Jobs/DeliverWeeklyReports.php)、[`app/Notifications/WeeklyReportReady.php`](../php/app/Notifications/WeeklyReportReady.php)、[`app/Models/WeeklyReport.php`](../php/app/Models/WeeklyReport.php)、[`resources/views/mail/weekly-report.blade.php`](../php/resources/views/mail/weekly-report.blade.php)、[`app/Models/Task.php`](../php/app/Models/Task.php)、[`routes/console.php`](../php/routes/console.php)、[`tests/Feature/WeeklyReportTest.php`](../php/tests/Feature/WeeklyReportTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `workflows.md`（`#defining-workflows`、`#starting-a-run-once`、`#steps`、`#retries-and-timeouts`、`#parallel-steps`、`#rules-for-handle`、`#commands`、`#testing`）、`tasks.md`（`#running-work-concurrently`、`#limiting-how-many-run-at-once`、`#background-work`、`#tasks-in-a-transaction`）、`queues.md#job-batches`
- Laravel（PHP）のドキュメント: Queues の「Job Chaining」「Job Batching」「Dealing With Failed Jobs」
