# 07. 期限が近いタスクのリマインド: コンソールコマンドとスケジューラ

## やりたいこと

- 毎朝、**期限が 24 時間以内**の未完了タスクを、担当者ごとに **1 通のメール**にまとめて知らせる
- 対象: 担当者がいて、`done` ではなく、ゴミ箱に入っておらず、期限が「今より後、24 時間後まで」のタスク
- 期限切れ（今より前）は対象外。「これから期限が来る」知らせにする
- 処理はコンソールコマンド `tasks:remind-due` にし、スケジューラが毎日 08:00（UTC）に動かす

```
cron（毎分）→ schedule:run → 08:00 なら tasks:remind-due
  → 期限が近いタスクを 1 クエリで集める → 担当者ごとにまとめる → 1 人 1 通をキューに積む → ワーカーが送る
```

期限は日付で入力し、その日の 23:59:59（UTC）として保存している（[04 章](04-tasks.md)）。08:00 に動かすと「今日が期限のタスク」がちょうど対象になり、明日が期限のタスクは明日の朝に知らせる。

## Laravel（PHP）ではこう

### コマンド

`sail artisan make:command RemindDueTasks` で作った [`app/Console/Commands/RemindDueTasks.php`](../php/app/Console/Commands/RemindDueTasks.php):

```php
#[Signature('tasks:remind-due')]
#[Description('Email each assignee their tasks due within 24 hours')]
class RemindDueTasks extends Command
{
    public function handle(): int
    {
        $now = now();

        $tasks = Task::query()
            ->incomplete()
            ->whereNotNull('assignee_id')
            ->where('due_at', '>', $now)
            ->where('due_at', '<=', $now->copy()->addDay())
            ->with(['assignee', 'project'])
            ->orderBy('due_at')
            ->orderBy('id')
            ->get();

        $byAssignee = $tasks->groupBy('assignee_id');

        foreach ($byAssignee as $assigneeTasks) {
            $assigneeTasks->first()->assignee->notify(new DueTasksReminder($assigneeTasks));
        }

        $this->info("Queued reminders to {$byAssignee->count()} assignees about {$tasks->count()} tasks.");

        return self::SUCCESS;
    }
}
```

- コマンド名と説明は属性 `#[Signature]` / `#[Description]`（Laravel 13 の雛形）。引数やオプションも `Signature` の文字列に書く（`'tasks:remind-due {--dry-run}'` など）
- **登録は書いていない。** `app/Console/Commands` のクラスは自動で読み込まれる（`php artisan list` に出る）
- ゴミ箱のタスクは `SoftDeletes` のグローバルスコープで自動的に外れる。未完了は [01 章](01-models.md) のスコープ `incomplete()`
- 「今」は `now()`。テストの `travelTo()` が効く
- `with(['assignee', 'project'])` で担当者とプロジェクトを先に読む（[05 章](05-relations-and-n-plus-1.md)。`preventLazyLoading` が有効なので、忘れるとテストで落ちる）

### まとめて 1 通: キューに積む Notification

[`app/Notifications/DueTasksReminder.php`](../php/app/Notifications/DueTasksReminder.php)（`sail artisan make:notification DueTasksReminder --markdown=mail.due-tasks-reminder`）:

```php
#[Tries(3)]
#[Backoff(10, 60)]
#[DeleteWhenMissingModels]
class DueTasksReminder extends Notification implements ShouldQueue
{
    use Queueable;

    /** @param  Collection<int, Task>  $tasks */
    public function __construct(public Collection $tasks) {}

    public function toMail(User $notifiable): MailMessage
    {
        return (new MailMessage)
            ->subject(__('Tasks due within 24 hours'))
            ->markdown('mail.due-tasks-reminder', ['assignee' => $notifiable, 'tasks' => $this->tasks]);
    }
}
```

本文はタスクの一覧なので、`line()` を並べるのではなく Markdown メールのビュー [`resources/views/mail/due-tasks-reminder.blade.php`](../php/resources/views/mail/due-tasks-reminder.blade.php) に書いた:

```blade
@foreach ($tasks as $task)
- [{{ $task->title }}]({{ route('projects.tasks.show', [$task->project_id, $task->id]) }}) ({{ $task->project->name }}, {{ __('due :date', ['date' => $task->due_at->format('Y-m-d')]) }})
@endforeach
```

キューの設定（`Tries` / `Backoff` / `DeleteWhenMissingModels`）は [06 章](06-events-queues-mail.md) の `TaskAssigned` と同じ。

### スケジュール

[`routes/console.php`](../php/routes/console.php):

```php
Schedule::command('tasks:remind-due')->dailyAt('08:00')->onOneServer();
```

- 時刻はアプリのタイムゾーン（`config/app.php` の `timezone`、ここでは `UTC`）。日本時間の 8 時にしたいなら `->timezone('Asia/Tokyo')` を足すだけ
- `onOneServer()` は複数のサーバーで `schedule:run` が動いても 1 台だけが実行するためのロック。ロックはキャッシュに置くので、全サーバーが共有するストア（`.env` の `CACHE_STORE=database` など）が要る
- 一覧は `sail artisan schedule:list`

## Laravel Go ではこう

### コマンド

[`commands/remind_due_tasks.go`](../go/commands/remind_due_tasks.go):

```go
type RemindDueTasks struct{}

func (*RemindDueTasks) Name() string { return "tasks:remind-due" }
func (*RemindDueTasks) Description() string {
	return "Email each assignee their tasks due within 24 hours"
}

func (*RemindDueTasks) Run(ctx context.Context, c *console.Console) error {
	now := date.Now(ctx)

	tasks, err := model.Query[models.Task]().
		Scope(models.UntrashedTasks).
		Scope(models.IncompleteTasks).
		WhereNotNull("assignee_id").
		WhereGt("due_at", now).
		WhereLe("due_at", now.Add(24*time.Hour)).
		With("assignee", "project").
		OrderBy("due_at").
		OrderBy("id").
		Get(ctx)
	// ...担当者ごとにまとめて
	for _, assignee := range assignees {
		reminder := mails.DueTasksReminder{Assignee: *assignee, Tasks: byAssignee[assignee.ID]}
		if err := mail.To(assignee).Queue(ctx, reminder); err != nil {
			return err
		}
	}

	c.Successf("Queued reminders to %d assignees about %d tasks.", len(assignees), len(tasks))

	return nil
}
```

- コマンドは `Name` / `Description` / `Run` を持つ型。オプションは `Flags(*flag.FlagSet)`、引数は `Arguments()` と `c.Args`（標準の `flag` パッケージ）
- **登録が要る。** [`commands/commands.go`](../go/commands/commands.go) の `All` に `&RemindDueTasks{}` を足す。`laravel make:command tasks:remind-due` なら自動で足してくれる（ここでは `laravel` CLI を使わず手で書いた）。書き忘れると `go run . tasks:remind-due` が「そんなコマンドはない」になる
- ゴミ箱は自前のソフトデリートなので `Scope(models.UntrashedTasks)` を**自分で付ける**（[01 章](01-models.md)）。PHP のように自動では外れない
- 「今」は `date.Now(ctx)`。`time.Now()` を使うとテストで時計を進められない
- `Run` が `error` を返すと終了コード 1 になり、エラーはレポート先（ログ）にも送られる。PHP の `return self::FAILURE` に当たる
- `c.Successf` などのメッセージは**標準エラー**に出る（結果を出す `c.Line` / `c.Table` は標準出力）。テストで見るときも `AssertErrorOutputContains` を使う

担当者ごとにまとめる部分は Go らしく素直に map とスライスで書いた（PHP の `groupBy` に当たる関数は無い）。順番を保つため、担当者のスライスは別に持つ。

### メール（Mailable）

[`mails/due_tasks_reminder.go`](../go/mails/due_tasks_reminder.go) と [`resources/views/mails/due-tasks-reminder.html`](../go/resources/views/mails/due-tasks-reminder.html):

```go
type DueTasksReminder struct {
	Assignee models.User
	Tasks    []models.Task
}
```

```html
<ul>
{{range .Tasks}}
    <li>
        <a href="{{route "projects.tasks.show" "project" .ProjectID "task" .ID}}">{{.Title}}</a>
        ({{.Project.Name}}, due {{.DueAt.Format "2006-01-02"}})
    </li>
{{end}}
</ul>
```

送るのは `mail.To(assignee).Queue(ctx, ...)`。06 章ではキューに積むジョブを自分で書いて中で `Send` したが、ここでは組み込みの `Queue` を使った。`Queue` は**その場でメールを描画し**、出来上がったメールをキューに積む（再試行は組み込みで 3 回、10 秒・1 分おき）。

### スケジュール

[`commands/schedule.go`](../go/commands/schedule.go):

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("tasks:remind-due").DailyAt("08:00").OnOneRunner()
}
```

- `bootstrap/app.go` の `Options.Schedule` にこの関数が渡っている（雛形のまま）
- `Command` は**アプリのバイナリを別プロセスで**起動する（`./app tasks:remind-due`）。関数を直接動かす `s.Call("name", fn)`、ジョブを積む `s.Job(jobs.X{})` もある
- 時刻は**常に UTC**。タイムゾーンを指定するメソッドは無い。日本時間の 8 時なら `DailyAt("23:00")`（日本に夏時間は無いので固定でよい）。夏時間のある地域はドキュメントの例どおり `TwiceDaily(13, 14).When(func...)` で現地時刻を確かめる
- `OnOneRunner()` は PHP の `onOneServer()` に当たる。ロックはキャッシュに置くので、全サーバーが共有するストア（`.env.example` の `CACHE_STORE=database`）が要る
- 一覧は `go run . schedule:list`（`--json` で機械向け、`-v` でコマンド行まで）

## 違いと理由

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| コマンドの定義 | `Command` を継承、`#[Signature]` の文字列に引数・オプション | `Name` / `Description` / `Run` を持つ型、オプションは `flag.FlagSet` |
| 登録 | `app/Console/Commands` を自動検出 | `commands.All` に手で書く |
| 戻り値 | `self::SUCCESS` / `self::FAILURE`（int） | `error`（`nil` で 0、エラーで 1、`console.Exit(n)` で任意） |
| スケジュールを書く場所 | `routes/console.php` の `Schedule::...` | `commands/schedule.go` の `Schedule(ctx, s)` |
| タイムゾーン | `->timezone('Asia/Tokyo')`、既定は `config('app.timezone')` | UTC だけ。時刻をずらすか `When` で確かめる |
| 1 台だけで動かす | `->onOneServer()` | `.OnOneRunner()` |
| ローカルで動かす | `sail artisan schedule:work` | `go run . schedule:work`（`laravel schedule:work`） |
| メールの内容が決まるとき | ワーカーが送るとき（`SerializesModels` がタスクを読み直す） | キューに積むとき（`Queue` がその場で描画する） |
| 時計を進めるテスト | `$this->travelTo()` / `$this->travel(1)->day()` | `client.TravelTo(...)` / `client.Travel(24 * time.Hour)` |

### メールの中身がいつの状態か

- PHP の `DueTasksReminder` はキューに入るとき Task の ID だけを保存し、ワーカーが DB から読み直して本文を作る。積んでからワーカーが拾うまでにタスクの名前が変われば、新しい名前で届く
- Go の `mail.Queue` は描画済みのメールを積むので、積んだ時点の内容で届く。ドキュメントにも「送る時点のデータで書きたいなら、自分のジョブで読み直して `Send` する」とある（06 章の作り）
- 毎朝のまとめは「その朝の時点の一覧」で十分なので、Go は組み込みの `Queue` で済ませた。PHP は 06 章とそろえて Notification にした（[06 章](06-events-queues-mail.md#php-は-notificationgo-は-mailable-にした理由)）
- どちらも、積んでから送るまでの間に完了・ゴミ箱になったタスクを除く処理は入れていない。リマインドはその朝の一覧であり、数分の差は気にしないことにした
- ただし PHP は、その間にプロジェクトごと削除されるとタスクが読み直せず、空の一覧のメールになりうる。コレクションの読み直しは見つからない行を黙って落とすだけで、`#[DeleteWhenMissingModels]` は効かない。そこで `shouldSend()` で `$this->tasks->isNotEmpty()` を確かめて送らないようにした。Go は描画済みのメールを積むので起きない

### 本番での動かし方

どちらも「cron で毎分 `schedule:run` を起動し、そのたびにスケジューラが今の分に動かすタスクを決める」。スケジュールはコードに書いてレビューとデプロイに乗り、サーバー側の cron は 1 行だけ。

```cron
# PHP
* * * * * cd /path/to/php && php artisan schedule:run >> /dev/null 2>&1

# Laravel Go（ビルドしたバイナリ）
* * * * * cd /path/to/go && ./app schedule:run >> /dev/null 2>&1
```

- Laravel Go の `schedule:run` は、その分に動かすタスクを**同時に**起動し、全部終わるまで待って終わる。失敗したタスクがあっても他は動かし、最後に終了コード 1 を返す。止まっていた間の分を後から取り戻すことはしない（PHP も同じ）
- どちらも、メールを実際に送るのはキューのワーカー（PHP `artisan queue:work`、Go `./app queue:work`）。スケジューラだけ動かしてワーカーが止まっていると、メールはキューに溜まるだけ
- Laravel Cloud はどちらもスケジューラを動かしてくれるので cron は要らない（Go のドキュメント `deployment.md`）
- 1 分未満の間隔のタスク（`EveryTenSeconds()` など）を使うなら、Go はデプロイ後に `./app schedule:interrupt` を流す。古いバイナリの `schedule:run` がその分の終わりまで動き続けるのを止めるため（PHP にも同じ名前のコマンドがある）
- 毎分のプロセス起動が重いとき、Laravel Go には `serve` の中で回す「tick」（`tasks.md`）もある。プロセス内のちょっとした繰り返し向けで、cron は要らないが、サーバーの台数分動く

## テスト

### Laravel（PHP）

[`tests/Feature/DueTaskReminderTest.php`](../php/tests/Feature/DueTaskReminderTest.php):

- `$this->travelTo('2026-12-24 08:00:00')` で時計を止め、`now()->addMinutes(...)` で期限を決めてタスクを作る（`fake()->dateTimeBetween` は `travelTo` の影響を受けないので、期限は必ず明示する）
- `Notification::fake()` → `$this->artisan('tasks:remind-due')->expectsOutput('...')->assertSuccessful()` → `Notification::assertSentTo($member, DueTasksReminder::class, fn ($n) => $n->tasks->pluck('id')->all() === [...])`
- 期限ちょうど 24 時間後は対象、25 時間後・期限切れ・done・担当者なし・期限なし・ゴミ箱は対象外
- 担当者ごとに 1 通（`assertSentTimes(DueTasksReminder::class, 2)`）で、別プロジェクトのタスクも同じ 1 通に入る
- 23:59:59 が期限のタスクを、前日の朝は対象外 → `travel(1)->day()` で当日の朝に対象 → 翌日の朝はもう対象外
- フェイクなし（`sync` + `array` メーラー）で動かし、件名・タスクの URL・エスケープ（`R&D's` が二重にならない）を見る
- `Queue::fake()` で取ったジョブを `unserialize(serialize($job))` して、プロジェクトを消してから `handle()` すると送られない（空の一覧を送らない）
- スケジュール自体は `app(Schedule::class)->events()` から取り出して `expression` が `0 8 * * *`、`onOneServer` が true かを見る

### Laravel Go

[`tests/feature/due_task_reminders_test.go`](../go/tests/feature/due_task_reminders_test.go):

- `client.TravelTo(time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC))` で時計を合わせ（そのまま止まる）、期限は `client.Now().Add(...)` で作る
- `emails := mailtest.New(client)` → `client.Command("tasks:remind-due").AssertSuccessful().AssertErrorOutputContains("...")` → `emails.AssertQueued(func(m mails.DueTasksReminder, email mail.QueuedEmail) bool {...})`。`Queue` で積んだメールは `AssertSent` ではなく `AssertQueued` / `AssertQueuedTimes` で見る。フェイクは描画済みのメールを持っているので、`email.Text` / `email.HTML` も同じ関数の中で確かめられる
- 対象と対象外、担当者ごとに 1 通、前日・当日・翌日の朝（`client.Travel(24 * time.Hour)`）は PHP と同じ組み合わせ
- スケジュールは `client.Command("schedule:list --json")` の出力に `"expression":"0 8 * * *","command":"app tasks:remind-due"` と `"on_one_server":true` があるかで見る。Laravel Go のドキュメントは「`schedule:run` をテストで動かさない。タスクの中身（コマンド・ジョブ・関数）を直接テストする」という方針

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Remind|Scheduled'
go run . schedule:list
go run . tasks:remind-due      # 今の時刻で一度だけ動かす

# PHP
cd php && ./vendor/bin/sail artisan test --filter=DueTaskReminder
./vendor/bin/sail artisan schedule:list
./vendor/bin/sail artisan tasks:remind-due
```

手で: 期限が今日か明日のタスクを担当者付きで作り、ワーカーを動かした状態で `tasks:remind-due` を実行する。PHP は Mailpit（http://localhost:8025）に「Tasks due within 24 hours」が届く。Go はワーカーのログにメールの件名と本文が出る（メーラーが log のため）。

## 読むファイル

- Go: [`commands/remind_due_tasks.go`](../go/commands/remind_due_tasks.go)、[`commands/commands.go`](../go/commands/commands.go)、[`commands/schedule.go`](../go/commands/schedule.go)、[`mails/due_tasks_reminder.go`](../go/mails/due_tasks_reminder.go)、[`resources/views/mails/due-tasks-reminder.html`](../go/resources/views/mails/due-tasks-reminder.html)、[`tests/feature/due_task_reminders_test.go`](../go/tests/feature/due_task_reminders_test.go)
- PHP: [`app/Console/Commands/RemindDueTasks.php`](../php/app/Console/Commands/RemindDueTasks.php)、[`routes/console.php`](../php/routes/console.php)、[`app/Notifications/DueTasksReminder.php`](../php/app/Notifications/DueTasksReminder.php)、[`resources/views/mail/due-tasks-reminder.blade.php`](../php/resources/views/mail/due-tasks-reminder.blade.php)、[`tests/Feature/DueTaskReminderTest.php`](../php/tests/Feature/DueTaskReminderTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `console.md`（`#writing-commands`、`#exit-status`、`#registering-commands`、`#testing-commands`）、`scheduling.md`（`#scheduling-commands-and-programs`、`#running-the-scheduler`、`#timezones`、`#running-on-one-runner`、`#testing`）、`deployment.md#queue-workers-and-the-scheduler`、`mail.md#queueing-mail`、`testing.md#time-travel`
