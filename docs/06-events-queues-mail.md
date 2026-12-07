# 06. 担当者への通知: イベント・リスナー・キュー・メール

## やりたいこと

- タスクの担当者が変わったら、**新しい担当者**にメールで知らせる
- 送信はキュー経由で非同期にする。リクエストはメールの送信を待たない
- 担当者が変わらない更新（ステータスだけ、同じ人のまま、担当を外す）では送らない
- キューで待っている間に別の人へ付け替えられたり、タスクがゴミ箱に入ったりしたら、そのメールは送らない（古い知らせになるため）

担当者が付くのは、タスクの作成（`POST /projects/{project}/tasks`）と更新（`PUT/PATCH /projects/{project}/tasks/{task}`）。メンバーを外したときに担当が外れる処理（[04 章](04-tasks.md)）は担当を外すだけなので、知らせない。

流れはどちらも同じ形にした。

```
コントローラ / ハンドラ ─(担当者が変わった)→ イベント TaskAssigned
  → リスナー → キューに積む → ワーカーが取り出す → まだ同じ人の担当か確かめる → メール
```

## Laravel（PHP）ではこう

### イベントを発行する

[`TaskController`](../php/app/Http/Controllers/TaskController.php):

```php
// store
TaskAssigned::dispatchIf($task->assignee_id !== null, $task);

// update
$task->update($request->taskAttributes());

TaskAssigned::dispatchIf($task->wasChanged('assignee_id') && $task->assignee_id !== null, $task);
```

- `wasChanged('assignee_id')` は「直前の `save()` / `update()` でその列が実際に変わったか」。同じ値を送っても変わったことにはならない
- イベントは `sail artisan make:event TaskAssigned` で作った [`app/Events/TaskAssigned.php`](../php/app/Events/TaskAssigned.php)。`Dispatchable`（`TaskAssigned::dispatch()` が使える）と `SerializesModels` を持つだけのクラス。雛形のブロードキャスト用のメソッドは使わないので消した

### リスナー

`sail artisan make:listener SendTaskAssignedNotification --event=TaskAssigned` で作った [`app/Listeners/SendTaskAssignedNotification.php`](../php/app/Listeners/SendTaskAssignedNotification.php):

```php
public function handle(TaskAssigned $event): void
{
    $event->task->assignee?->notify(new TaskAssignedNotification($event->task));
}
```

- **登録は書いていない。** Laravel 11 以降はイベントの自動検出（event discovery）があり、`app/Listeners` の `handle` の引数の型からどのイベントを聞くかを決める。テストの `Event::assertListening(TaskAssigned::class, SendTaskAssignedNotification::class)` で、つながっていることを確かめている
- リスナー自体は同期で動く（`ShouldQueue` を付けていない）。キューに積むのは次の Notification

### キューに積む Notification

`sail artisan make:notification TaskAssigned` で作った [`app/Notifications/TaskAssigned.php`](../php/app/Notifications/TaskAssigned.php):

```php
#[Tries(3)]
#[Backoff(10, 60)]
#[DeleteWhenMissingModels]
class TaskAssigned extends Notification implements ShouldQueue
{
    use Queueable;

    public function __construct(public Task $task) {}

    public function via(object $notifiable): array
    {
        return ['mail'];
    }

    public function shouldSend(User $notifiable, string $channel): bool
    {
        return $this->task->assignee_id === $notifiable->id && ! $this->task->trashed();
    }

    public function toMail(User $notifiable): MailMessage
    {
        return (new MailMessage)
            ->subject(__('You were assigned: :title', ['title' => $this->task->title]))
            // ...本文の行
            ->action(__('Open the task'), route('projects.tasks.show', [$this->task->project_id, $this->task->id]));
    }
}
```

- `ShouldQueue` を付けると、`notify()` はその場で送らず `SendQueuedNotifications` というジョブをキューに積む
- **`SerializesModels`**: 親クラスの `Notification` がすでに `use SerializesModels` している。キューに積むときモデルは「クラス名と ID」だけになり、ワーカーで取り出すときに DB から読み直される。だから `shouldSend` で見る `$this->task` はワーカーが動いた時点の最新の行。読み直しのクエリはグローバルスコープを外す（`Model::newQueryForRestoration`）ので、ソフトデリート済みの行も返り、`trashed()` で判定できる
- `shouldSend` が `false` を返すとそのチャンネルには送らない。キューで待っている間に付け替えられた・ゴミ箱に入ったときはここで止まる
- `#[Tries]` `#[Backoff]` はキューの属性（Laravel 13）。メールサーバーが一時的に落ちていても 10 秒後・60 秒後にやり直す。`#[DeleteWhenMissingModels]` は、読み直すときに行が消えていたら（ユーザーの退会など）失敗にせずジョブを捨てる
- メールは `MailMessage` で組み立てる。Laravel 標準のメールのレイアウト（ボタン付き）で描画される

### キューとメールの設定

- キュー: `.env` の `QUEUE_CONNECTION=redis`（[`.env.example`](../php/.env.example) も変えた）。Sail の `redis` コンテナに積む。`phpredis` 拡張は Sail のイメージに入っている
- メール: `.env.example` は最初から `MAIL_MAILER=smtp`、`MAIL_HOST=mailpit`。Sail の Mailpit が受け取り、http://localhost:8025 で読める
- テスト: [`phpunit.xml`](../php/phpunit.xml) が `QUEUE_CONNECTION=sync`、`MAIL_MAILER=array` にしている。フェイクを使わないテストでは、ジョブはその場で動き、メールは配列に溜まる

## Laravel Go ではこう

### イベントを発行する

イベントはただの構造体。[`events/tasks.go`](../go/events/tasks.go):

```go
type TaskAssigned struct {
	Task       models.Task
	AssigneeID int64
}
```

[`actions/tasks.go`](../go/actions/tasks.go)（画面と JSON API の両方のハンドラから呼ぶ。[09 章](09-json-api.md)で `handlers/tasks` から移した）:

```go
func CreateTask(ctx context.Context, task *models.Task) error {
	if err := model.Create(ctx, task); err != nil {
		return err
	}

	announceAssignee(ctx, task, 0)

	return nil
}

func UpdateTask(ctx context.Context, task *models.Task, values db.Values) error {
	before := assigneeOf(task)
	if err := model.Update(ctx, task, values); err != nil {
		return err
	}

	announceAssignee(ctx, task, before)

	return nil
}
```

```go
func announceAssignee(ctx context.Context, task *models.Task, before int64) {
	assignee := assigneeOf(task)
	if assignee == 0 || assignee == before {
		return
	}

	if err := event.Dispatch(ctx, events.TaskAssigned{Task: *task, AssigneeID: assignee}); err != nil {
		laravel.Report(ctx, err)
	}
}
```

- Eloquent の `wasChanged` に当たるものはないので、更新前の値を取っておいて比べる（`model.Update` は書いた列を構造体に読み直す）
- `event.Dispatch` はリスナーを順に呼び、エラーがあれば返す。タスクはもう保存済みなので、ここでリクエストを失敗にせず `laravel.Report` でエラーを報告するだけにした（Laravel Go の `events.md#failures` のやり方）

### キューに積むリスナー（queued listener）

[`listeners/tasks.go`](../go/listeners/tasks.go):

```go
type SendTaskAssignedEmail struct {
	Task       models.Task `queue:"model"`
	AssigneeID int64
}

func QueueTaskAssignedEmail(e events.TaskAssigned) SendTaskAssignedEmail {
	return SendTaskAssignedEmail{Task: e.Task, AssigneeID: e.AssigneeID}
}

func (SendTaskAssignedEmail) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j SendTaskAssignedEmail) Handle(ctx context.Context) error {
	if j.Task.IsTrashed() || j.Task.AssigneeID == nil || *j.Task.AssigneeID != j.AssigneeID {
		return queue.Delete()
	}

	if err := model.Load(ctx, &j.Task, "assignee", "project"); err != nil {
		return err
	}

	return mail.To(j.Task.Assignee).Send(ctx, mails.TaskAssigned{Task: j.Task})
}
```

[`listeners/listeners.go`](../go/listeners/listeners.go):

```go
var All = []laravel.Listener{
	laravel.ListenQueued(QueueTaskAssignedEmail),
}
```

- **queued listener は 2 つの部品でできている**: イベントからジョブを作る関数（`QueueTaskAssignedEmail`）と、ジョブ（`Handle` を持つ構造体）。`laravel.ListenQueued` で登録すると、イベントが来るたびにジョブをキューに積む。ジョブの型は Laravel Go が自動でキューに登録するので `jobs.All` には書かない
- **`queue:"model"`**: キューには Task の ID だけが入り、ワーカーが `Handle` の前に DB から読み直す。PHP の `SerializesModels` と同じ考え方。リレーションは保存されないので、`Handle` の中で `model.Load` する。読み直すときに行がなければ、ワーカーはジョブを実行せずに捨てる（既定。失敗にしたいなら `FailWhenMissingModels`）
- 誰に知らせるか（`AssigneeID`）はただの値として持つ。読み直した Task の担当者と違えば、その間に付け替えられたということなので `queue.Delete()` で捨てる。ゴミ箱は自前のソフトデリート（[01 章](01-models.md)）なので、読み直しでも削除済みの行が返り、`IsTrashed()` で判定できる
- **登録を忘れると何も起きない。** Laravel Go は自動検出をしないので、`listeners.All` に書かないとイベントを発行しても誰も聞いていない（エラーにもならない）
- 雛形にあった `ExampleEvent` と `HandleExample` は消した

### メール（Mailable）

[`mails/task_assigned.go`](../go/mails/task_assigned.go):

```go
type TaskAssigned struct {
	Task models.Task
}

func (m TaskAssigned) Build() mail.Message {
	return mail.Message{
		Subject: "You were assigned: " + m.Task.Title,
		View:    "mails.task-assigned",
		Data:    m,
	}
}
```

本文は [`resources/views/mails/task-assigned.html`](../go/resources/views/mails/task-assigned.html)（`html/template`）。`{{template "mail::layout" .}}` で Laravel Go 標準のレイアウトに入れ、`mail::panel`・`mail::button` の部品を使う。リンクは `route "projects.tasks.show" "project" .Task.ProjectID "task" .Task.ID` で、`APP_URL` から始まる URL になる（メールはリクエストの外で描画されるので）。プレーンテキスト版は HTML から自動で作られる。

- `mail.To(user)` には `MailAddress()` を持つ値を渡す。`models.User` には [02 章](02-auth.md)の時点で付いている
- ジョブの中では `Send`（その場で送る）を使う。`Queue` を使うと「キューのジョブがさらにメールをキューに積む」二段になるうえ、送信の失敗をこのジョブのリトライで扱えない

### キューとメールの設定

- キュー: 雛形のまま `QUEUE_CONNECTION=database`（`jobs` テーブル。マイグレーション済み）。Redis にもできる（`QUEUE_CONNECTION=redis`）が、Go 側は雛形の既定に合わせた
- メール: `MAIL_MAILER=log`。Laravel Go の組み込みのメーラーは `resend`・`ses`・`log`・`failover` だけで、**SMTP が無い**ので Mailpit には送れない（自前のトランスポートを書けば送れる）。`log` はワーカーのログに宛先・件名・本文（テキスト）を出す
- テスト: [`tests/tests.go`](../go/tests/tests.go) が `QUEUE_CONNECTION=sync`、`MAIL_MAILER=log`。テストでは Laravel Go が全部のジョブを `sync` に回す

## イベント・リスナー・キュー・メール・通知の比較

| もの | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| イベント | クラス（`make:event`）。`Dispatchable` で `TaskAssigned::dispatch($task)` | ただの構造体。`event.Dispatch(ctx, events.TaskAssigned{...})` |
| リスナーの登録 | 自動検出（`handle` の引数の型） | `listeners.All` に `laravel.Listen` / `laravel.ListenQueued` で並べる |
| キューに積むリスナー | リスナーに `ShouldQueue` を付ける | `laravel.ListenQueued(イベント→ジョブの関数)` |
| ジョブ | クラス（`make:job`）、`handle()` | 構造体と `Handle(ctx) error`。`jobs.All` に並べる（queued listener のジョブは不要） |
| モデルをジョブに持たせる | `SerializesModels`（クラス名と ID だけ積み、取り出すときに読み直す） | フィールドに `queue:"model"`（ID だけ積み、`Handle` の前に読み直す） |
| 行が消えていたら | 既定は失敗。`#[DeleteWhenMissingModels]` で捨てる | 既定で捨てる。`FailWhenMissingModels` で失敗にする |
| リトライ | `#[Tries(3)]` `#[Backoff(10, 60)]`（またはプロパティ） | `JobOptions()` の `Tries` `Backoff` |
| 途中でやめる | Notification なら `shouldSend` が `false` | `Handle` から `queue.Delete()` |
| メール | Mailable（`make:mail`）か、Notification の `toMail` の `MailMessage` | Mailable（`Build() mail.Message`）と `html/template` のビュー |
| 通知（Notification） | 1 つの知らせをメール・Slack・DB などのチャンネルに配る。`ShouldQueue` でキューに | `notifications.md` にあり、メール・SMS・Slack に配れる。今回は使わず Mailable を直接送った |
| 開発中のメール | Sail の Mailpit（SMTP） | `log` メーラー（SMTP のメーラーが無い） |

### PHP でイベント + リスナーを選んだ理由（Observer にしなかった理由）

Eloquent の Observer（`TaskObserver::updated` で `wasChanged('assignee_id')` を見る）でも同じことができる。どの経路で担当者が変わっても拾えるのが利点。今回はイベント + リスナーにした。

- **何が起きたかがコントローラに書いてある。** 「担当者が付いたら知らせる」はアプリの決まりで、モデルの保存のたびに走る処理ではない。Observer だと `update()` の 1 行の裏で通知が飛ぶので、コントローラを読んでも分からない
- **ファクトリーやシーダーでは送りたくない。** Observer はファクトリーで担当付きのタスクを作るたびに動く（テストやシーダーで止めるには `withoutEvents` などが要る）
- **Go と同じ形になる。** Laravel Go にもモデルのイベント（`model.Updated[models.Task]` と `e.Changed("assignee_id")`）があり Observer と同じことができるが、issue の指定どおり担当者の変更というイベントを自分で発行した。両方を同じ形にしておくと見比べやすい

代わりに、担当者を変える経路を増やしたときは、そこでもイベントを発行する必要がある（今は作成と更新の 2 か所）。

### キューに積めなかったとき

- Go はタスクの保存後に `event.Dispatch` の失敗を `laravel.Report` で報告し、リクエストは成功させている（メールが行かないだけ）
- PHP は標準の書き方のまま（`dispatchIf` を包んでいない）なので、Redis が落ちていて `notify()` がジョブを積めないと、タスクは保存済みのまま 500 になる。合わせたいなら `rescue(fn () => TaskAssigned::dispatchIf(...), report: true)` で包む

### PHP は Notification、Go は Mailable にした理由

- PHP は issue の指定どおり `make:notification`。Laravel では「ユーザーへの短い知らせ」は Notification にするのが標準で、`shouldSend` で送る直前に止められる
- Go は issue の指定どおり「イベント → キューのジョブ → Mailable」。Laravel Go にも Notification はあるが、送るのがメールだけで、ジョブの `Handle` で止める判断ができるので、Mailable を直接送るほうが部品が少ない

## ワーカーの起動

キューに積んだジョブは、ワーカーが動いていないと実行されない。

```sh
# Go: サーバー・キューワーカー・Vite をまとめて起動（中身は npm run dev）
cd go && laravel dev
# ワーカーだけなら
cd go && laravel queue:work        # laravel CLI が無ければ go run . queue:work

# PHP: ワーカー（Redis のキューを見る）
cd php && ./vendor/bin/sail artisan queue:work
# 1 件だけ / 空になったら止める
./vendor/bin/sail artisan queue:work --once
./vendor/bin/sail artisan queue:work --stop-when-empty
```

- Go の `laravel dev` はコードや `.env` が変わるとワーカーも作り直す。単独で `queue:work` を動かしているときは、コードを変えたらワーカーを止めて起動し直す（PHP の `queue:work` も同じ。`sail artisan queue:restart` で止められる）

## テスト

担当者を変えたら積まれること・変わらなければ積まれないこと・積まれたものがメールになることを、両方で確かめている。

### Laravel（PHP）

[`tests/Feature/TaskAssignmentTest.php`](../php/tests/Feature/TaskAssignmentTest.php):

- `Queue::fake()` → 作成のリクエスト → `Queue::assertPushed(SendQueuedNotifications::class, fn ($job) => $job->notification instanceof TaskAssignedNotification && ...)`。Notification が本当にキューに積まれることを見る
- `Notification::fake()` → 更新 → `Notification::assertSentTo($member, TaskAssignedNotification::class)` / `assertNothingSent()`
- フェイクなし（`sync` + `array` メーラー）で作成すると、メールが 1 通届き、件名・期限・タスクの URL が入っている
- ワーカーの読み直しを再現: `Queue::fake()` で取ったジョブを `unserialize(serialize($job))` してから `handle()` する。`SerializesModels` がここで DB から読み直すので、その前に付け替える・ゴミ箱に入れると送られない

### Laravel Go

[`tests/feature/task_assignment_test.go`](../go/tests/feature/task_assignment_test.go):

- `queued := queuetest.New(client)` → リクエスト → `queued.AssertPushed(func(job queuetest.Job[listeners.SendTaskAssignedEmail]) bool {...})` / `queued.AssertNothingPushed()`。フェイクも積んだジョブを一度保存して読み戻すので、キューに入らないジョブならここで落ちる
- `emails := mailtest.New(client)` だけを入れてリクエストすると、ジョブは `sync` で動き `Send` まで進む → `emails.AssertSent(func(m mails.TaskAssigned, email *mail.Email) bool {...})` で宛先・件名・本文を見る
- ジョブを直接 1 回動かす: `client.Attempt(listeners.SendTaskAssignedEmail{...}).AssertDeleted()`（付け替え済み・ゴミ箱）
- 注意: `eventtest.New` と `queuetest.New` を同時に入れると、イベントのフェイクがリスナーを止めるので何も積まれない。queued listener はキューのフェイクだけで確かめる

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait してから）
cd go && go test ./tests/feature -run 'Assign'

# PHP
cd php && ./vendor/bin/sail artisan test --filter=TaskAssignment
```

手で: ワーカーを起動し、タスクを作って（または編集して）担当者を選ぶ。PHP は http://localhost:8025（Mailpit）に「You were assigned: ...」が届く。Go はワーカーのログに `mail logged ... subject="You were assigned: ..."` と本文が出る。

## 読むファイル

- Go: [`events/tasks.go`](../go/events/tasks.go)、[`listeners/tasks.go`](../go/listeners/tasks.go)、[`listeners/listeners.go`](../go/listeners/listeners.go)、[`mails/task_assigned.go`](../go/mails/task_assigned.go)、[`resources/views/mails/task-assigned.html`](../go/resources/views/mails/task-assigned.html)、[`actions/tasks.go`](../go/actions/tasks.go)（`announceAssignee`）、[`tests/feature/task_assignment_test.go`](../go/tests/feature/task_assignment_test.go)
- PHP: [`app/Events/TaskAssigned.php`](../php/app/Events/TaskAssigned.php)、[`app/Listeners/SendTaskAssignedNotification.php`](../php/app/Listeners/SendTaskAssignedNotification.php)、[`app/Notifications/TaskAssigned.php`](../php/app/Notifications/TaskAssigned.php)、[`app/Http/Controllers/TaskController.php`](../php/app/Http/Controllers/TaskController.php)、[`app/Http/Controllers/Api/TaskController.php`](../php/app/Http/Controllers/Api/TaskController.php)、[`tests/Feature/TaskAssignmentTest.php`](../php/tests/Feature/TaskAssignmentTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `events.md`（`#queued-listeners`、`#failures`、`#testing-queued-listeners`）、`queues.md`（`#models-in-jobs`、`#job-options`、`#releasing-deleting-and-failing`、`#running-the-worker`、`#faking-the-queue`）、`mail.md`（`#writing-mailables`、`#mail-views`、`#sending-mail`、`#testing`）、`models.md#events`
