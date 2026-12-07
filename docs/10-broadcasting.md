# 10. リアルタイム更新: ブロードキャストとチャンネル認可（Reverb）

## やりたいこと

- タスクのステータスが変わったら、**同じプロジェクトを開いている他のメンバーの画面**に、再読み込みなしで反映する
- 反映する画面はタスク一覧（`/projects/{project}/tasks`）とタスク詳細（`/projects/{project}/tasks/{task}`）
- チャンネルはプロジェクトごとのプライベートチャンネル `projects.{project}`。**メンバー以外は購読できない**（画面が 404 になる人は、チャンネルにも入れない）
- 変更した本人のタブには送らない（そのタブはリダイレクトで新しいページを受け取っている）。同じ人の別のタブには送る
- ステータスが変わらない更新（タイトルだけ、同じステータスを送り直す）では送らない
- 画面からの更新（`PATCH /projects/{project}/tasks/{task}`）でも、JSON API（`PATCH /api/projects/{project}/tasks/{task}`、[09 章](09-json-api.md)）からの更新でも送る

流れはどちらも同じ形。

```
更新 ─(status が変わった)→ イベント TaskStatusChanged
  → キューに積む → ワーカーが Reverb に HTTP で送る
  → Reverb が private-projects.{id} を購読しているブラウザへ WebSocket で配る
  → ブラウザ（Inertia の live props）が tasks / task の prop だけ部分リロード

ブラウザ ─(購読したい)→ POST /broadcasting/auth → チャンネルの認可コールバック（メンバーか）
  → アプリが REVERB_APP_SECRET で署名 → その署名を Reverb に見せて購読する
```

Reverb はデータベースにもセッションにも触らない。「誰が購読してよいか」はアプリが決めて署名し、Reverb は署名を確かめるだけ。

### 送るもの（ペイロード）

```json
{ "project_id": 1, "task_id": 27, "status": "doing" }
```

チャンネルの購読者は全員同じペイロードを受け取るので、メンバー全員が見てよいものだけにした。画面は受け取った値を使わず、prop を部分リロードしてサーバーから取り直す（権限ごとに見えるものが違っても、いつものハンドラ / コントローラが絞る）。

## Laravel（PHP）ではこう

### 入れる: `install:broadcasting`

```sh
./vendor/bin/sail artisan install:broadcasting --reverb --without-node --no-interaction
./vendor/bin/sail npm install --save-dev laravel-echo pusher-js @laravel/echo-react
```

- `config/broadcasting.php`・`config/reverb.php`・[`routes/channels.php`](../php/routes/channels.php) ができ、[`bootstrap/app.php`](../php/bootstrap/app.php) の `withRouting` に `channels:` が足される（`/broadcasting/auth` のルートもこれで入る）
- `laravel/reverb` を composer で入れ、`reverb:install` が `.env` に `REVERB_APP_ID` / `KEY` / `SECRET` を書く
- [`resources/js/app.tsx`](../php/resources/js/app.tsx) に `configureEcho({ broadcaster: 'reverb' })` を差し込む
- 非対話で動かすために `--without-node` にして、コマンドが入れるのと同じもの（`laravel-echo` `pusher-js` `@laravel/echo-react`）を `sail npm install --save-dev` で入れた（コマンドの npm は tty を使い、PHP の npm は Sail の中で動かす約束なので）

### イベント: `ShouldBroadcast`

`sail artisan make:event TaskStatusChanged` で作った [`app/Events/TaskStatusChanged.php`](../php/app/Events/TaskStatusChanged.php):

```php
class TaskStatusChanged implements ShouldBroadcast
{
    use Dispatchable, InteractsWithSockets, SerializesModels;

    public function __construct(public Task $task) {}

    public function broadcastOn(): array
    {
        return [new PrivateChannel('projects.'.$this->task->project_id)];
    }

    public function broadcastWith(): array
    {
        return [
            'project_id' => $this->task->project_id,
            'task_id' => $this->task->id,
            'status' => $this->task->status,
        ];
    }
}
```

- `ShouldBroadcast` を付けると、イベントを発行したときにブロードキャストのジョブがキューに積まれる（すぐ送るなら `ShouldBroadcastNow`）
- `broadcastWith` が無いと **public プロパティ全部**がペイロードになる。ここでは `Task` モデルがまるごと出てしまうので、出すものを絞った
- イベント名は既定でクラス名（`App\Events\TaskStatusChanged`）。`broadcastAs()` で変えられる

### 発行する: `broadcast()->toOthers()`

[`TaskController::update`](../php/app/Http/Controllers/TaskController.php) と [`Api\TaskController::update`](../php/app/Http/Controllers/Api/TaskController.php) の両方:

```php
$task->update($request->taskAttributes());

TaskAssigned::dispatchIf(...);

if ($task->wasChanged('status')) {
    broadcast(new TaskStatusChanged($task))->toOthers();
}
```

- `toOthers()` は、リクエストの `X-Socket-ID` ヘッダーの接続を配信先から外す（イベントに `InteractsWithSockets` が要る）。ヘッダーを送るのは Inertia の live props のクライアント（後述）。API の呼び出しにはヘッダーが無いので全員に届く
- 担当者の通知と同じく、PHP は画面と API の 2 か所に書く（[09 章](09-json-api.md)のとおりアクションに切り出していない）

### チャンネルの認可: `routes/channels.php`

```php
Broadcast::channel('projects.{project}', function (User $user, Project $project) {
    return $user->can('view', $project);
});
```

- `{project}` は型宣言があればルートモデルバインディングで `Project` になる（無い ID は `404` ではなく購読拒否の `403`）
- 判定は画面と同じ `ProjectPolicy::view`（[03 章](03-crud-and-policy.md)）。Policy は非メンバーに `denyAsNotFound` を返すが、`can()` は真偽値だけを見るので `false` になる
- ログインしていなければコールバックは呼ばれず `403`

### 画面: Inertia の live props

```php
// index
'tasks' => Inertia::live($tasks, TaskStatusChanged::class, new PrivateChannel("projects.{$project->id}")),

// show
'task' => Inertia::live($task->load([...]), new TaskStatusChanged($task)),
```

```tsx
// resources/js/app.tsx
configureEcho({ broadcaster: 'reverb' });

createInertiaApp({
    // ...
    live: import.meta.env.VITE_REVERB_APP_KEY ? echo() : undefined,
});
```

- `Inertia::live(値, イベント, チャンネル)` は「このイベントがこのチャンネルに来たら、この prop を部分リロードする」という印をページに付ける。購読・購読解除・`X-Socket-ID` の送信・連続したイベントのまとめ（既定 1 秒に 1 回）はクライアントがやる
- イベントのインスタンスを渡せば、チャンネルは `broadcastOn()` から読む（show）。一覧にはタスクが 1 件に決まらないので、クラス名とチャンネルを渡した（index）。クラス名だけだとコンストラクタを通さずに作ろうとして、`$this->task` が無くて失敗する
- ページの各コンポーネント（`pages/tasks/index.tsx` など）は変えていない。props が新しくなれば描き直されるだけ
- `VITE_REVERB_APP_KEY` が無い `.env`（この PR より前に作ったもの）だと、購読するときに Pusher のクライアントが「キーが無い」と例外を投げる。そのときは live props を使わず、今までどおりの静的なページにした

### Sail に Reverb を足す

Sail に Reverb のサービスは用意されていないので、[`compose.yaml`](../php/compose.yaml) にアプリと同じイメージで `reverb` サービスを足し、`SUPERVISOR_PHP_COMMAND`（Sail のイメージが起動するコマンド。既定は `artisan serve`）を `artisan reverb:start` に差し替えた。

```yaml
reverb:
    build: ...                      # laravel.test と同じ
    image: 'sail-8.4/app'
    ports:
        - '${FORWARD_REVERB_PORT:-8091}:8080'
    environment:
        SUPERVISOR_PHP_COMMAND: '/usr/bin/php -d variables_order=EGPCS /var/www/html/artisan reverb:start --host=0.0.0.0 --port=8080'
```

[`.env.example`](../php/.env.example) では、**アプリから見た Reverb** と **ブラウザから見た Reverb** の場所が違う:

```ini
BROADCAST_CONNECTION=reverb
REVERB_HOST=reverb          # アプリ（laravel.test コンテナ）→ Docker のネットワークでサービス名
REVERB_PORT=8080
FORWARD_REVERB_PORT=8091    # ホストに出すポート

VITE_REVERB_HOST=localhost  # ブラウザ → ホストの 8091
VITE_REVERB_PORT="${FORWARD_REVERB_PORT}"
```

## Laravel Go ではこう

### 最初から入っている

`laravel new --go` の雛形に、ブロードキャストの部品は最初からある。

- [`routes/channels.go`](../go/routes/channels.go)（サンプルの `example-channel`）と、[`bootstrap/app.go`](../go/bootstrap/app.go) の `Routes.Channels`（これで `POST /broadcasting/auth` ができる）
- `.env.example` の `BROADCAST_CONNECTION=log` と `REVERB_*` / `VITE_REVERB_*`
- Reverb サーバーそのもの: `laravel reverb:start`（フレームワークに入っていて、別のプログラムは要らない）

足したのはフロントの Echo だけ（`broadcasting.md#installing-echo` のとおり）。

```sh
npm install @laravel/echo-react laravel-echo pusher-js
```

### イベント: `BroadcastOn` を持つ構造体

[`events/tasks.go`](../go/events/tasks.go):

```go
type TaskStatusChanged struct {
	ProjectID int64             `json:"project_id"`
	TaskID    int64             `json:"task_id"`
	Status    models.TaskStatus `json:"status"`
}

func (e TaskStatusChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("projects.%d", e.ProjectID))}
}
```

- **`BroadcastOn` があれば、それだけでブロードキャストされるイベント**になる。`ShouldBroadcast` のような印は無い
- ペイロードは構造体の JSON（`json` タグ）。モデルを持たせずに、出す 3 つだけをフィールドにした（`BroadcastWith` で別の形にもできる）
- イベント名は型の名前（`TaskStatusChanged`）。名前空間が付かないので、Echo の設定で `namespace: false` にする
- 既定でキューを通る（`BroadcastNow() bool` を足すとすぐ送る）。キューのワーカーは `laravel dev` が起動している

### 発行する: `actions.UpdateTask` の中で

[`actions/tasks.go`](../go/actions/tasks.go):

```go
func UpdateTask(ctx context.Context, task *models.Task, values db.Values) error {
	assignee, status := assigneeOf(task), task.Status
	if err := model.Update(ctx, task, values); err != nil {
		return err
	}

	announceAssignee(ctx, task, assignee)
	announceStatus(ctx, task, status)

	return nil
}

func announceStatus(ctx context.Context, task *models.Task, before models.TaskStatus) {
	if task.Status == before {
		return
	}

	err := event.Dispatch(broadcast.ToOthers(ctx), events.TaskStatusChanged{...})
	if err != nil {
		laravel.Report(ctx, err)
	}
}
```

- 画面のハンドラも API のハンドラもこの関数を通るので、1 か所に書けば両方で送られる
- `broadcast.ToOthers(ctx)` は、ctx がリクエストで `X-Socket-ID` ヘッダーがあれば、そのタブを外す。ハンドラは `r`（`*web.Request` は `context.Context`）をそのまま渡しているので、アクションの中で呼べば足りる。ヘッダーが無い（API など）なら誰も外さない
- 送るのに失敗しても（Reverb が止まっているなど）タスクは保存済みなので、リクエストは失敗させずに `laravel.Report` で記録するだけ（担当者の通知と同じ扱い）

### チャンネルの認可: `routes/channels.go`

```go
func Channels(channel *routing.Channels) {
	channel.Private("projects.{project}", projectChannel)
}

func projectChannel(r *web.Request, _ *models.User) (bool, error) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return false, err
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return false, err
	}

	return true, nil
}
```

- コールバックは**ハンドラと同じ `*web.Request`** を受け取るので、`model.FromRoute` も `auth.Authorize` も画面と同じに書ける
- `auth.Authorize` が返す `404`（非メンバー、`DenyAsNotFound`）や、無いプロジェクトの `404` は、購読拒否の `403` に変わる（ブラウザには理由を見せず、ログに理由を書く）
- ログインしていなければコールバックは呼ばれず `403`。`user` は nil にならない

### 画面: Inertia の live props

```go
// Index
"tasks": inertia.Live(tasks.WithQueryString(), events.TaskStatusChanged{ProjectID: project.ID}),

// Show
"task": inertia.Live(task, events.TaskStatusChanged{ProjectID: project.ID}),
```

```tsx
// resources/js/app.tsx
configureEcho({ broadcaster: 'reverb', namespace: false });

createInertiaApp({
    // ...
    live: import.meta.env.VITE_REVERB_APP_KEY ? echo() : undefined,
});
```

- `Live` はイベントの `BroadcastOn()` と型名だけを読む（送りはしない）。`ProjectID` だけ入れたイベントを渡せば、チャンネルが決まる
- Laravel Go のドキュメント（`broadcasting.md#receiving-broadcasts`）は、「イベントが来たら props を取り直すだけなら、Echo のリスナーを手で書かずに live props を使う」としている
- 詳細ページも**プロジェクトのチャンネル**を聞くので、同じプロジェクトの別のタスクが変わっても `task` を取り直す。タスクごとのチャンネルを足すほどではないと判断した（取り直しは 1 秒に 1 回までにまとめられる）

### ポート

Reverb の既定のポートは 8080 で、PHP 側（Sail の `APP_PORT=8080`）とぶつかる。Go の [`.env.example`](../go/.env.example) は 8090 にした。

```ini
BROADCAST_CONNECTION=reverb
REVERB_SERVER_PORT=8090   # reverb:start が listen するポート
REVERB_HOST=localhost     # アプリとブラウザが接続する先
REVERB_PORT=8090
```

`REVERB_SERVER_*` は「どこで待つか」、`REVERB_HOST` / `REVERB_PORT` は「どこへつなぐか」で、別の変数になっている（`websockets.md#server-address`）。Go はアプリも Reverb もホストで動くので同じ値でよい。

## 違いと理由

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| 入れ方 | `install:broadcasting --reverb`（設定・チャンネルのファイル・composer・npm・`app.tsx`） | 雛形に最初からある。足すのは npm の Echo だけ |
| Reverb サーバー | 別パッケージ `laravel/reverb`。`artisan reverb:start`。本番でも自分で動かせる | フレームワークに入っている `laravel reverb:start`。**ローカル開発用**。本番は Laravel Cloud の Reverb を使う前提（`websockets.md#production`） |
| ブロードキャストするイベント | `implements ShouldBroadcast`（すぐなら `ShouldBroadcastNow`） | `BroadcastOn()` メソッドがあるだけ（すぐなら `BroadcastNow() bool`） |
| ペイロード | public プロパティ全部。絞るなら `broadcastWith()` | 構造体の JSON（`json` タグ）。`BroadcastWith()` も可 |
| イベント名 | クラス名 `App\Events\TaskStatusChanged`（`broadcastAs()` で変更可） | 型名 `TaskStatusChanged`（`BroadcastAs()` で変更可。Echo は `namespace: false`） |
| 本人のタブを外す | `broadcast($event)->toOthers()`（イベントに `InteractsWithSockets`） | `event.Dispatch(broadcast.ToOthers(ctx), ev)`（ctx に持たせる） |
| 発行する場所 | 画面と API のコントローラの 2 か所 | `actions.UpdateTask` の 1 か所 |
| チャンネルの認可 | `Broadcast::channel('projects.{project}', fn (User $user, Project $project) => ...)`。引数はバインド済みのモデル | `channel.Private("projects.{project}", fn(r, user) (bool, error))`。ハンドラと同じく `r` から `FromRoute` |
| live props の宣言 | `Inertia::live(値, イベント, チャンネル)` | `inertia.Live(値, イベント)` / `.Live(...)` / `.LiveOn(チャンネル, イベント)` |
| `log` / `discard` での購読 | null ブロードキャスタは認可をしない | `log` / `discard` では、コールバックが許しても**必ず 403**（署名できるのは Reverb の接続だけ） |

- **画面は live props にした**: issue には「Laravel Echo で購読」とある。live props は Inertia が Echo を使って購読する仕組みで、Go のドキュメントが「props を取り直すだけならこちら」と勧めている。PHP 側の `inertia-laravel`（3.8）と `@inertiajs/react`（3.11、lock 済み）にも同じものがあるので、両方そろえた。`useEcho` で手で聞いて `router.reload({ only: [...] })` を呼ぶのと同じことを、宣言だけで書ける
- **ペイロードは使わず取り直す**: Go には `BroadcastProps()` で新しい props をペイロードに入れて、取り直しのリクエストを省く方法もある（`inertia.md#broadcast-new-values`）。ただし購読者全員に同じ値が届くので、一覧（フィルタやページで中身が違う）には向かない
- **Go の `.env.example` は `log` から `reverb` に変えた**: `log` のままだと、コールバックが許しても購読が 403 になり、画面が更新されない。代わりに Reverb を起動していないと、ブロードキャストのジョブが届かずにリトライする（次の「動かし方」）

## テスト

両方とも同じ組み合わせ: ステータスを変えるとプロジェクトのチャンネルに 1 回送られる（チャンネル・ペイロード）、`X-Socket-ID` があればそのタブを外す、ステータスが変わらない更新では送らない、API からの変更でも送る、一覧と詳細のページに live props の印が付いている、メンバー（owner / member）は購読できる・非メンバーと無いプロジェクトとゲストは `403`。

### Laravel（PHP）

[`tests/Feature/BroadcastingTest.php`](../php/tests/Feature/BroadcastingTest.php):

- `Event::fake([TaskStatusChanged::class])` → `Event::assertDispatched(fn (TaskStatusChanged $event) => ...)`。`broadcast()` もイベントの発行を通るので、フェイクで捕まえられる。チャンネルは `$event->broadcastOn()`、ペイロードは `$event->broadcastWith()`、外したタブは `$event->socket`
- live props の印は `->viewData('page')['liveProps']`
- 購読の認可は `POST /broadcasting/auth`（`socket_id` と `channel_name`）。`phpunit.xml` は `BROADCAST_CONNECTION=null` で、null ブロードキャスタは認可そのものをしないので、`describe` の `beforeEach` で `reverb` の接続に切り替えた。**チャンネルは起動時の既定の接続に登録される**ので、切り替えたあとに `routes/channels.php` を読み直している。Reverb が動いている必要はない（署名はアプリだけでできる）

### Laravel Go

[`tests/feature/broadcasting_test.go`](../go/tests/feature/broadcasting_test.go):

- `broadcasts := broadcasttest.New(client)` → `broadcasts.AssertBroadcasted(func(e events.TaskStatusChanged, b broadcasttest.Broadcast) bool {...})`。`b.Channels` / `b.Payload()`（数値は `float64`）/ `b.Socket` / `b.Queued`。ほかに `AssertBroadcastedTimes` / `AssertNotBroadcasted`
- live props の印は `client.ActingAs(&user).Get(path).Reload()`（Inertia の JSON で取り直す）→ `AssertJSONPath("liveProps.tasks.listeners", ...)`
- 購読の認可は `client.ActingAs(&user).Post("/broadcasting/auth", url.Values{...})`。テストの既定（`tests.New`）は `BROADCAST_CONNECTION=discard` で必ず 403 になるので、`tests.New(t, laraveltest.Env(...))` で `reverb` と仮の鍵にした
- つまずき: `queuetest.New` を入れたテストでステータスを変えると、ブロードキャストのジョブ（`laravel.broadcast.deliver`）がキューに積まれて `AssertNothingPushed` が落ちる。ドキュメントのとおり `broadcasttest.New` も入れる（[`task_assignment_test.go`](../go/tests/feature/task_assignment_test.go)）

## 動かし方

### Go

```sh
cd go
# .env が前からあるなら、.env.example の BROADCAST_CONNECTION と REVERB_* を写す
laravel dev              # サーバー・キューワーカー・Vite（8000 が埋まっていれば .env に SERVER_PORT=8010）
laravel reverb:start     # 別のターミナルで。ws://localhost:8090。--debug で接続や配信が見える
```

- ブラウザを 2 つ（片方はシークレットウィンドウなど）で別のメンバーとしてログインし、同じプロジェクトのタスク一覧を開く。片方でステータスを変えると、もう片方の一覧が変わる
- Reverb を起動していないと、ブロードキャストのジョブは届かずにリトライする（`broadcasting.md#delivery-and-transactions`。画面の操作はそのまま動く）。使わないなら `.env` を `BROADCAST_CONNECTION=log` に戻す（購読は 403 になり、画面は静的なまま）

### PHP

```sh
cd php
# .env が前からあるなら、.env.example の BROADCAST_CONNECTION・REVERB_*・FORWARD_REVERB_PORT・VITE_REVERB_* を写す
./vendor/bin/sail up -d                  # reverb サービスも起動する（ws://localhost:8091）
./vendor/bin/sail artisan queue:work     # ブロードキャストはキュー（redis）を通る
./vendor/bin/sail npm run build          # VITE_REVERB_* はビルド時に埋め込まれる。dev なら sail npm run dev
```

- ログは `./vendor/bin/sail logs -f reverb`

### ポートのまとめ

| | アプリ | Reverb（ブラウザから） |
| --- | --- | --- |
| Go | 8000（`SERVER_PORT`） | 8090（`REVERB_SERVER_PORT` / `REVERB_PORT`） |
| PHP | 8080（`APP_PORT`） | 8091（`FORWARD_REVERB_PORT`。コンテナの中は 8080） |

どちらの Reverb も既定は 8080 で、そのままだと PHP のアプリ（8080）とぶつかる。8081 は別のアプリが使うことがあるので避けた。

## 読むファイル

- Go: [`events/tasks.go`](../go/events/tasks.go)、[`actions/tasks.go`](../go/actions/tasks.go)、[`routes/channels.go`](../go/routes/channels.go)、[`handlers/tasks/tasks.go`](../go/handlers/tasks/tasks.go)（`Index` / `Show` の `inertia.Live`）、[`resources/js/app.tsx`](../go/resources/js/app.tsx)、[`.env.example`](../go/.env.example)、[`tests/feature/broadcasting_test.go`](../go/tests/feature/broadcasting_test.go)
- PHP: [`app/Events/TaskStatusChanged.php`](../php/app/Events/TaskStatusChanged.php)、[`app/Http/Controllers/TaskController.php`](../php/app/Http/Controllers/TaskController.php)、[`app/Http/Controllers/Api/TaskController.php`](../php/app/Http/Controllers/Api/TaskController.php)、[`routes/channels.php`](../php/routes/channels.php)、[`bootstrap/app.php`](../php/bootstrap/app.php)、[`config/broadcasting.php`](../php/config/broadcasting.php)、[`config/reverb.php`](../php/config/reverb.php)、[`resources/js/app.tsx`](../php/resources/js/app.tsx)、[`compose.yaml`](../php/compose.yaml)、[`.env.example`](../php/.env.example)、[`tests/Feature/BroadcastingTest.php`](../php/tests/Feature/BroadcastingTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `broadcasting.md`（特に `#authorizing-subscriptions`、`#dispatch-options`、`#delivery-and-transactions`、`#testing`）、`websockets.md`（`#server-address`、`#running-the-server`、`#production`）、`inertia.md#live-props`、`csrf.md`
