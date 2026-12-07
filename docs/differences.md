# 設計の違い: Laravel Go が Laravel PHP から変えているところ

01 章から 11 章で同じアプリを両方で書いてみて、Laravel Go が Laravel（PHP）とわざと違う作りにしていると感じたところをまとめる。各項目に、このリポジトリで実際にそれに出会った場面と、詳しく書いた章へのリンクを付けた。

Laravel Go 側の「理由」は、なるべく同梱ドキュメント（`go.laravel.com` v0.2.0 の `docs/`）に書いてあることから引いた。ドキュメントに理由が書かれていないものは、そう断ってある。最後に、意図かどうか分からないが **v0.2.0 には無かったもの**を別にまとめた。

| 違い | 一言で | 主な章 |
| --- | --- | --- |
| [置いただけでは動かない](#置いただけでは動かない自動検出をしない) | ディレクトリを走査しない。`bootstrap.Options()` に並べたものだけが動く | 00、06、07、11 |
| [サービスコンテナが無い](#サービスコンテナが無い) | 引数に注入されない。ハンドラーが `r` から順に取り出す | 00、03、04 |
| [状態は context で渡す](#状態は-context-で渡すグローバルな状態が無い) | `auth()` や `now()` のようなグローバルな入口が無い。`ctx` を受けた関数だけが読める | 00、02、07、10 |
| [遅延読み込みをしない](#遅延読み込みをしない) | 読み込んでいないリレーションは空。N+1 は書けないが、読み忘れは静かに起きる | 01、05、09 |
| [入力は型で受ける](#入力は型で受ける型付きバリデーション) | 配列と規則の文字列ではなく、構造体と規則の関数 | 03、04、08、09 |
| [エラーは戻り値](#エラーは戻り値例外を投げない) | 例外を投げず、`web.Fail(err)` に渡す | 03、06、09 |
| [条件を暗黙に足さない](#条件を暗黙に足さないグローバルスコープが無い) | グローバルスコープが無い。絞り込みはクエリを書いた場所に見える | 01、04、07 |
| [モデルのフックとイベント](#モデルのフックとイベントはあるが副作用は-action-に並べた) | Laravel Go にもある。ただし副作用は `actions/` に並べることが多かった | 06、08、11 |
| [名前より型と値で結び付ける](#名前より型と値で結び付ける) | ミドルウェア・能力・ハンドラーは値。打ち間違いはコンパイルで分かる | 02、03 |
| [部品だけを渡す](#部品だけを渡す画面や流れはアプリが書く) | Fortify や Sanctum のような「全部入り」が無い。ハンドラーはアプリが書く | 02、09 |
| [1 つのプロセスが長く動く](#1-つのプロセスが長く動き並行に動かせる) | goroutine で並行に動かせる。落ちたら消えるので、残したい区切りは Workflow に | 00、11 |
| [設定ファイルが無い](#設定ファイルが無く起動時にまとめて検査する) | `.env` を型付きで読み、起動時にまとめて検査する | 00、02、10 |

## 置いただけでは動かない（自動検出をしない）

**Laravel（PHP）**: ディレクトリを走査して見つけてくれる。マイグレーションは `database/migrations/` に置けば `migrate` が実行し、コマンドは `app/Console/Commands/` に置けば登録され、リスナーは `handle` の引数の型からどのイベントを聞くかが決まり、Policy はモデルの名前から探される。

**Laravel Go**: 何も走査しない。`bootstrap/app.go` の `Options()` に渡した一覧（`migrations.All`、`commands.All`、`listeners.All`、`jobs.All`、`workflows.All`）にあるものだけが動く。同梱ドキュメントの言い方では「Laravel doesn't look through your directories, so it runs only the code that `bootstrap.Options` lists」（`structure.md#adding-your-own-packages`）。Mailable や Policy の能力は自分のコードが直接呼ぶので、一覧に書かなくてよい。

このリポジトリで出会ったこと:

- 担当者への通知のリスナーは、`listeners.All` に `laravel.ListenQueued(...)` を書かないと、イベントを出しても誰も聞いておらず、**エラーにもならない**（[06 章](06-events-queues-mail.md#キューに積むリスナーqueued-listener)）。PHP 側は書かなくても `Event::assertListening` が通る
- `tasks:remind-due` は `commands.All` に足すまで「そんなコマンドは無い」になった（[07 章](07-scheduler-and-commands.md#コマンド-1)）。`laravel make:command` を使えば自動で足される
- 週次レポートの Workflow は `workflows.All` に書いて `Options.Workflows` に渡さないと、ワーカーが run を進められない（[11 章](11-workflows-vs-batches.md#始め方と登録)）
- 逆に queued listener のジョブは Laravel Go が自動でキューに登録するので、`jobs.All` に書かない（[06 章](06-events-queues-mail.md#キューに積むリスナーqueued-listener)）

理由: Go は import と型で依存がコンパイル時に決まり、リフレクションで型を探し回る文化がない。何が動くかを `bootstrap/app.go` から import をたどって追える（[00 章](00-overview.md#違いと理由)）。代わりに「書き忘れると黙って動かない」ので、テストで確かめる。

## サービスコンテナが無い

**Laravel（PHP）**: サービスコンテナがクラスを解決して、コントローラーのメソッドの引数に入れてくれる。`store(StoreProjectRequest $request)` と書けば、メソッドに入る前に認可と検証が済んだ入力が来るし、`Project $project` と書けば URL の ID から引いたモデルが来る。`Storage::`、`Gate::` のような Facade もコンテナの中身を呼ぶ窓口。

**Laravel Go**: ハンドラーは `func(r *web.Request) *web.Response` で、引数は `r` だけ。入力（`r.Validate[T]()`）、ルートのモデル（`model.FromRoute`）、認可（`auth.Authorize`）を、ハンドラーが自分で順に取り出す。DB・キャッシュ・メール・ストレージ・キューは最初から context に載っていて、`model.Query`、`mail.To`、`storage.From(ctx)` で使う。外部 API のクライアントのような自前の依存は `services/services.go` の `Services` 構造体にフィールドとして持たせ、起動時に `services.New` で 1 回だけ作り、`services.From(ctx)` で取り出す（`services.md`）。

このリポジトリで出会ったこと:

- プロジェクトの作成は、PHP は `store(StoreProjectRequest $request)` の 1 行の裏で認可と検証が済む。Go は `r.Validate[ProjectInput]()` → `actions.CreateProject` → `inertia.Flash` を上から書く（[03 章](03-crud-and-policy.md#コントローラー--ハンドラー)）
- 自分で順番を書くので、順番を間違えられる。Go は「認可してから検証」を自分で並べないと、member が空の名前で更新したときに 403 ではなく検証エラーが返る。PHP の Form Request は `authorize()` を必ず先に呼ぶ（[03 章](03-crud-and-policy.md#違いと理由-2)）
- タスクは「プロジェクトを認可 → そのプロジェクトからタスクを探す」を `viewableTask` にまとめた。PHP はバインディング（ミドルウェア）が先にタスクを引き、そのあとコントローラーで認可する（[04 章](04-tasks.md#違いと理由)）。この順番の違いで、API で「非メンバーが、そのプロジェクトに無いタスクを PATCH した」ときだけ PHP は 404、Go は 403 になった（[09 章](09-json-api.md#やりたいこと)）
- 外部のサービスを呼ぶ機能が無かったので、このリポジトリの `Services` は雛形のまま空

理由: 同梱ドキュメント（`lifecycle.md`、`services.md`）によると、アプリは起動時に 1 回だけ組み立てられ、状態はグローバル変数ではなくアプリに持たせる。だからテストごとに別のアプリを作って並列に走らせられる。`Services` は全リクエストで共有されるので、ゴルーチン安全である必要がある（`structure.md#services-and-settings`）。

## 状態は context で渡す（グローバルな状態が無い）

**Laravel（PHP）**: `auth()->user()`、`now()`、`config('app.name')`、`Storage::` は、どこからでも呼べる。いま処理しているリクエストはコンテナが覚えている。

**Laravel Go**: アプリはリクエスト・ジョブ・コマンドの `context.Context` に入っている。ハンドラーでは `r` がその context。下の層の関数は `ctx context.Context` を最初の引数に取り、`models.CurrentUser(ctx)`、`date.Now(ctx)`、`config.From(ctx)`、`storage.From(ctx)` で読む（`context.md`）。`context.Background()` を渡すと、どの context を渡すべきかを書いたメッセージで panic する。

このリポジトリで出会ったこと:

- キューのジョブにはログインユーザーがいない。PHP は `auth()->user()` が `null` になるだけだが、Go の `auth.User` は panic する。誰のためのジョブかはジョブのフィールドに持たせた（[02 章](02-auth.md#現在のユーザーの取り方)、[06 章](06-events-queues-mail.md#キューに積むリスナーqueued-listener)）
- 「今」は `date.Now(ctx)`。`time.Now()` で書くと `client.TravelTo` が効かず、リマインドのテストで時計を進められない（[07 章](07-scheduler-and-commands.md#コマンド-1)）。スコープの `WherePast` もクエリを実行するときに `ctx` の時計を読む（[01 章](01-models.md#違いと理由-4)）
- 「変更した本人のタブには送らない」は、PHP は `broadcast(...)->toOthers()` をコントローラー 2 か所に書いた。Go は `broadcast.ToOthers(ctx)` が ctx の中の `X-Socket-ID` を読むので、ハンドラーから `r` を受け取った `actions.UpdateTask` の中に 1 回書けば画面と API の両方で効いた（[10 章](10-broadcasting.md#発行する-actionsupdatetask-の中で)）
- トランザクションも context で運ぶ。`db.Transaction` のコールバックに渡る `ctx` を使わないと、その書き込みはトランザクションの外で走る（[03 章](03-crud-and-policy.md#コントローラー--ハンドラー)）
- `task.Map` で並行に動かす関数も、受け取った `ctx` でそのままクエリを書ける（[11 章](11-workflows-vs-batches.md#aggregate-ステップの中)）

理由: 「Laravel keeps none of the application's state in global variables」（`lifecycle.md`）。テストを並列に走らせられ、どの関数がリクエストの外（ジョブ・コマンド・テスト）でも動くかが引数の型で分かる。`*web.Request` ではなく `context.Context` を取る関数は、ジョブやコマンドからも呼べる（`context.md#where-each-context-comes-from`）。

## 遅延読み込みをしない

**Laravel（PHP）**: `$task->project` はプロパティに見えるが、読み込んでいなければその場でクエリを投げる（遅延読み込み）。書くのは楽だが、ループの中で触ると N+1 になる。`Model::preventLazyLoading()` で開発中だけ例外にできる（既定は無効）。

**Laravel Go**: リレーションはただの構造体のフィールドで、`With` / `model.Load` / `model.Related` を呼ばない限り空のまま。「Reading a relationship field never runs a query behind the scenes」（`model-relationships.md`）。クエリには必ず `ctx` を渡すので、DB に問い合わせている場所が呼び出しを見れば分かる。

このリポジトリで出会ったこと:

- タスク一覧の N+1 を防ぐテストを両方に書き、わざと N+1 を入れると両方とも落ちることを確かめた。ただ、Go で N+1 を入れるにはループの中に `model.LoadCount(r, ...)` を自分で書く必要があり、うっかりでは起きない（[05 章](05-relations-and-n-plus-1.md#n1-を入れたら落ちることも確かめた)）
- 失敗のしかたが逆。PHP（`preventLazyLoading` を有効にした開発中）は読み忘れが例外になる。Go は `With("tags")` を忘れるとエラーにならず「タグ 0 個」の画面になる。だから Go 側はテストで props の中身まで確かめた（[05 章](05-relations-and-n-plus-1.md#laravel-go-リレーションはただのフィールド)）
- `belongs_to` の読み忘れは nil で、`task.Project.Name` と読むと panic する（[01 章](01-models.md#eloquent-はリレーションを読むと裏でクエリが走るlaravel-go-は走らない)）
- 件数も型が先。PHP の `withCount('comments')` は `comments_count` が勝手に生えるが、Go は `CommentsCount *int` を宣言しておかないと panic する（[05 章](05-relations-and-n-plus-1.md#一覧の-eager-loading)）
- API で担当者の読み込みを忘れると、PHP の `whenLoaded` はキーごと消え、Go の構造体は `"assignee": null` になる。Go のほうは「担当者なし」と見分けが付かないので、テストで担当者ありの形を確かめた（[09 章](09-json-api.md#レスポンスの形-構造体と-json-タグ)）

理由: Go のフィールドアクセスはただのメモリの読み出しで、PHP のマジックメソッド（`__get`）に当たる仕組みがない。クエリに要る `context.Context` もフィールドを読むときには渡せない。だから「読み込んだものだけが入っている」作りにして、N+1 を書けないようにしている（[01 章](01-models.md#違いと理由-3)）。

## 入力は型で受ける（型付きバリデーション）

**Laravel（PHP）**: 規則は文字列の配列（`'required|string|max:255'`）で、検証済みの入力は連想配列（`$request->validated()`）。モデルへの一括代入は `#[Fillable]` で守る。

**Laravel Go**: 入力の形を構造体で書き、`Rules()` でフィールドのポインターに規則を付ける。`r.Validate[T]()` が本文を構造体に読み込み、検証まで済ませる（`validation.md`）。型そのものが規則の一部になり、`string` / `nullable` に当たる規則は無い（`*string` なら NULL 可）。

このリポジトリで出会ったこと:

- 規則は `&f.Name` のようにポインターで指すので、フィールド名の打ち間違いはコンパイルエラーになる（[03 章](03-crud-and-policy.md#form-request--型付きバリデーション)）
- 部分更新は、PHP は `sometimes` を付けた Form Request を継承で作った。Go は `validation.Sometimes[T]` を使い、作成用の `NewTask` と更新用の `TaskChanges` を別の型にした。`Sometimes` のまま `db.Values` に入れると、送られなかった列は UPDATE から外れる（[04 章](04-tasks.md#部分更新のバリデーション)）
- 一覧の絞り込み（クエリ文字列）も構造体で受ける。`r.QueryInto` は合わない値をエラーにせずゼロ値にするので、PHP の `$request->enum()` と同じ「変な値は無視」になる。ただし無視した後の値は Go は `""`、PHP は `null`（[04 章](04-tasks.md#違いと理由-1)）
- アップロードも入力構造体の `*web.Upload` フィールドで受ける。`$request->file()` のような取り出し方は無い（[08 章](08-storage.md#検証-webupload-と-rulemimes--rulemax)）
- `#[Fillable]` に当たるものはモデルに無い。入力構造体から必要なフィールドだけをモデルに写す（`NewTask.Task()`、`TaskChanges.Values()`）。この写す関数を画面と API で共有できた（[01 章](01-models.md#違いと理由-1)、[09 章](09-json-api.md#認可と検証-画面の入力型をそのまま使う)）

理由: 「you describe the input you expect as a Go struct and give its fields rules」（`validation.md`）。検証を通った後の値が型付きで手に入るので、`$request->validated('tag_ids') ?? []` のような配列の取り出しが要らない。

## エラーは戻り値（例外を投げない）

**Laravel（PHP）**: `firstOrFail()` は 404、`Gate::authorize()` は 403、`ValidationException` は 422 の例外を投げ、フレームワークが受け止めてレスポンスにする。`api/*` なら同じ例外が JSON になる。

**Laravel Go**: 関数は `error` を返し、ハンドラーは `return web.Fail(err)` に渡す。エラーの種類（`*db.NotFoundError`、`auth.Deny`、検証エラー）でステータスが決まり、API のルートでは JSON になる（`errors.md`）。

このリポジトリで出会ったこと:

- 401・403・404・422・429 の JSON の形は、両方とも自分では何も書かずにそろった（[09 章](09-json-api.md#エラーの返し方-1)）
- 検証のあとで分かるエラー（もうメンバーか）は、Go は `return web.Invalid("email", "...")`。PHP はクロージャの規則か `ValidationException::withMessages` を投げる（[03 章](03-crud-and-policy.md#form-request--型付きバリデーション)）
- 保存した後の通知でキューに積めなかったとき、Go は `event.Dispatch` のエラーを `laravel.Report` で報告するだけにして、リクエストは成功させた。PHP の標準の書き方では例外がそのまま上がり、タスクは保存済みなのに 500 になる（[06 章](06-events-queues-mail.md#キューに積めなかったとき)）。エラーが値なので「ここは失敗にしない」がコードに見える
- 返す場所が見えるぶん、`if err != nil { return web.Fail(err) }` が並び、ハンドラーは PHP のコントローラーより長くなる

## 条件を暗黙に足さない（グローバルスコープが無い）

**Laravel（PHP）**: `SoftDeletes` を付けると、グローバルスコープで削除済みの行が**どのクエリからも自動で**除かれる（リレーション経由でも、ルートモデルバインディングでも）。

**Laravel Go**: グローバルスコープが無い（同梱ドキュメントのスコープは `Scope(...)` に渡す普通の関数だけ。`models.md#scopes`）。ソフトデリートの仕組みも v0.2.0 には無い。絞り込みは、クエリを書いた場所に必ず書いてある。ドキュメントに理由は書かれていないが、「裏でクエリを走らせない」「自動で探さない」と同じ向きの作り。

このリポジトリで出会ったこと:

- ソフトデリートは自前で作った。削除は `actions.TrashTask`、絞り込みはスコープ `UntrashedTasks`、リレーション経由は `model:"has_many,scope=Untrashed"`（[01 章](01-models.md#ソフトデリート)）
- `model.Query[models.Task]()` から直接読むときは、`.Scope(models.UntrashedTasks)` を**自分で付ける**。リマインドのコマンドで付けた。PHP は何もしなくても外れる（[07 章](07-scheduler-and-commands.md#コマンド-1)）
- タスクを `model.FromRoute[models.Task]` で直接探すと、他のプロジェクトのタスクにも、ゴミ箱のタスクにも届く。だから必ずプロジェクトから `model.Related(&project, "tasks")` でたどった（[04 章](04-tasks.md#違いと理由)）
- 逆に、キューで読み直すときは削除済みの行も返るので、`IsTrashed()` で判断できた。PHP も読み直しはグローバルスコープを外す（`newQueryForRestoration`）（[06 章](06-events-queues-mail.md#キューに積む-notification)）

## モデルのフックとイベントはあるが、副作用は action に並べた

**Laravel（PHP）**: モデルイベント（`creating`・`saving`・`deleted`・`forceDeleting` など）と Observer で、保存・削除のたびに処理を走らせられる。どこから保存しても効くのが利点で、`update()` の 1 行の裏で何が起きるかはコントローラーから見えない。モデルイベントはその場で同期的に動く（Observer やリスナーに `ShouldHandleEventsAfterCommit` を付けるとコミット後）。

**Laravel Go**: 同じものがある（`models.md#hooks`、`models.md#events`）。

- **フック**: モデルにメソッドを生やすだけで動く（登録は要らない）。`Creating(ctx)`、`Updating(ctx, values)`、`Deleting(ctx)`。書き込みと同じトランザクションの中で、行が変わる**前**に走り、値を変えたりエラーで止めたりできる
- **イベント**: 書き込みの後に `model.Created[M]` / `model.Updated[M]` / `model.Deleted[M]` が出る。リスナーは `listeners.All` に登録する。トランザクションの中ならコミットまで待ち、ロールバックされたら呼ばれない。`model.Updated` は `e.Changed("column")` で前後の値が分かる
- どちらも、1 件のモデルに対する書き込みでしか走らない。クエリの一括更新・削除、`model.InsertMany`、`model.Upsert`、DB のカスケードでは走らない（PHP も一括更新とカスケードではモデルイベントが起きない）

過去の章で「Laravel Go にはフックが無い」と書いた箇所は無かった（このまとめを書くときに 00〜11 章を読み返して確かめた）。使ったところと、使わなかったところ:

| 場面 | Laravel（PHP） | Laravel Go | 章 |
| --- | --- | --- | --- |
| 完了したら `completed_at` を入れる | モデルの `saving` イベント | フック `Creating` / `Updating`（**使った**） | [11](11-workflows-vs-batches.md#完了した日時を持たせたcompleted_at) |
| 担当者が変わったらメール | 自分で出すイベント `TaskAssigned` + リスナー（Observer にしなかった） | 自分で出すイベント `events.TaskAssigned`（`model.Updated[Task]` は使わなかった） | [06](06-events-queues-mail.md#php-でイベント--リスナーを選んだ理由observer-にしなかった理由) |
| ステータスが変わったら配信 | コントローラー 2 か所で `broadcast()` | `actions.UpdateTask` の中で `event.Dispatch` | [10](10-broadcasting.md#違いと理由) |
| 添付の行を消したらファイルも消す | モデルイベント `deleted` / `forceDeleting` / `deleting` | `actions.DeleteProject` に手順を並べた（フック・イベントは使わなかった） | [08](08-storage.md#違いと理由) |

- `completed_at` は「どこから保存しても必ず守りたい決まり」なので、両方ともモデルの層に置いた。Go の `Updating` はモデル（`t`）がまだ古い値を持ち、新しい値は `values` から読む。しかも `values` は今の値から変わった列だけに絞られている。PHP の `saving` は `$task` がもう新しい値で、古い値は `getOriginal()` で読む
- 添付のファイルは、Go のフックだと行より先にファイルを消すことになり、イベントの時点ではカスケードで添付の行が消えていてパスが読めない。そこで「パスを読む → 行を消す → ファイルを消す」を action に並べた。PHP の書き方（`deleting` でファイルを先に消す）だと、行の削除が失敗したときにファイルだけ無い添付が残りうる
- 担当者のメールは「アプリの決まり」で保存のたびに走る処理ではないので、両方とも明示的に出すイベントにした。ファクトリーやシーダーで担当付きのタスクを作るたびにメールが飛ぶのも避けられる

`actions/` に何度も使う複数手順の処理を置くのは、Laravel Go のスキル（`writing-laravel-go-apps`）の方針。画面と API の両方から呼ぶ `CreateTask` / `UpdateTask` に担当者の通知とブロードキャストを入れたので、Go は 1 か所、PHP は画面と API のコントローラーに 1 行ずつになった（[09 章](09-json-api.md#認可と検証-画面の入力型をそのまま使う)）。

## 名前より型と値で結び付ける

**Laravel（PHP）**: ミドルウェアは文字列の別名（`'auth'`、`'verified'`、`'throttle:api'`）、Policy の能力は文字列（`Gate::authorize('update', $project)`）、resource ルートはメソッド名の規約で結び付く。打ち間違いは実行するまで分からない。

**Laravel Go**: ミドルウェアは値（`auth.Authenticate{}`）、能力は関数（`models.UpdateProject(&project)`）、resource ルートは構造体のフィールドに入れた関数（`routing.Resource{Index: projects.Index}`）、イベントは構造体の型。名前や引数の型の間違いはコンパイルで分かる。

このリポジトリで出会ったこと:

- Policy は登録も探索も無く、モデルのファイルに `auth.Ability[User]` を返す関数を書くだけだった（[03 章](03-crud-and-policy.md#違いと理由-3)）
- レート制限も値。名前付きのリミッター（`throttle:api`）が無いので、`ThrottlePerMinute(60).WithBucket("api")` をルートに直接書いた。同じ上限のルートは数を共有するので、バケット名で分ける必要があった（[09 章](09-json-api.md#ルートとレート制限-1)）
- ただし全部が型ではない。リレーションの名前（`With("assignee")`、`.For("project", ...)`）とルート名は文字列。間違えると最初に使ったテストで panic し、正しい名前を一覧してくれる（[01 章](01-models.md#違いと理由-6)）
- 列名も文字列だが、存在しない列をクエリに書くと組み立てた時点で panic して正しい列名を一覧する（[01 章](01-models.md#違いと理由-1)）

## 部品だけを渡す（画面や流れはアプリが書く）

**Laravel（PHP）**: パッケージが流れごと持っている。認証は Fortify がルートとコントローラーを持ち、アプリは画面と規則を差し込むだけ。API トークンは Sanctum がテーブル・発行・照合・期限・abilities まで持つ。API の出力は API Resource。

**Laravel Go**: 部品（関数とミドルウェア）を渡し、ハンドラーはアプリが書く。「Your application provides the pages and forms」（`authentication.md`）。

このリポジトリで出会ったこと:

- 認証は `auth.Attempt`、`auth.Login`、`auth.SendVerificationLink`、`auth.VerifyEmail` を使って、登録・ログイン・メール確認のハンドラーを自分で書いた。数十行ずつで、流れがアプリのコードとして全部見える（[02 章](02-auth.md#違いと理由-1)）
- ログインの回数制限は、PHP はミドルウェアで全部のリクエストを数えて 429。Go はドキュメントのやり方で、ハンドラーの中で失敗だけを数え、超えたらフォームの検証エラーとして出す（[02 章](02-auth.md#違いと理由-3)）
- API トークンは、Laravel Go にあるのが「リクエストガード」（`auth.Via`）だけなので、`api_tokens` テーブル・発行・照合を 30 行ほどで書いた（[09 章](09-json-api.md#トークン認証-用意されているのはリクエストガードまで)）
- API の出力は、出す項目だけを持つ構造体に詰め替える関数を書いた（[09 章](09-json-api.md#レスポンスの形-構造体と-json-タグ)）

## 1 つのプロセスが長く動き、並行に動かせる

**Laravel（PHP）**: PHP-FPM はリクエストごとにアプリを作り直す。1 つのリクエストやジョブの中は 1 本の流れで、並行に動かしたいならジョブに分けてキューに積み、ワーカーを増やす。

**Laravel Go**: 起動時に 1 回だけアプリを組み立て、1 つのプロセスが全リクエストを受ける。1 つの処理の中で goroutine を使える。素の `go` 文より、`ctx` の取り消しや panic を扱う `task` パッケージ（`task.Run`、`task.Map`）を勧めている（`tasks.md`）。goroutine の仕事はプロセスが落ちると消えるので、残したい区切りは Workflow のステップかジョブにする。

このリポジトリで出会ったこと:

- 週次レポートのプロジェクトごとの集計は、PHP は 1 プロジェクト 1 ジョブにして `Bus::batch` で並行に動かし、結果を `weekly_reports` テーブルに書いて次の段階に渡した。Go は Workflow の 1 ステップの中で `task.Map` で並行に数え、結果は関数の戻り値として集めた（[11 章](11-workflows-vs-batches.md#php-との考え方の違い)）
- 途中で落ちたときに「どこまで済んだか」を、Go は Workflow が保存したステップで知っている。PHP は「送信は 1 通 1 ジョブ」というジョブの分け方で自分で作った（[11 章](11-workflows-vs-batches.md#違いと理由)）
- `r.Background` はレスポンスの後に動くが、キューを通らないので試し直さず、プロセスが落ちれば消える。届かないと困る週次レポートには使わなかった（[11 章](11-workflows-vs-batches.md#rbackground-は今回使わない)）
- WebSocket サーバー（Reverb）は、Laravel Go ではフレームワークに入っていて `laravel reverb:start` で動く（ローカル開発用）。PHP は別パッケージ（[10 章](10-broadcasting.md#違いと理由)）

## 設定ファイルが無く、起動時にまとめて検査する

**Laravel（PHP）**: `config/*.php` に既定値と `env()` を書き、`config:cache` で固める。間違いは使ったときに分かることが多い。

**Laravel Go**: 設定ファイルは無く、`.env` の環境変数を型付きで読む。環境変数では書けない変更だけ `Options.Configure` で書く。起動時に設定とルートをまとめて検査し、問題を全部並べてから止まる（`lifecycle.md`）。

このリポジトリで出会ったこと:

- メール確認のルート `verification.verify` に `{id}` か `{hash}` が無いと起動しない。名前で結び付いているものは起動時に検査される（[02 章](02-auth.md#違いと理由-4)）
- Reverb は「どこで待つか」（`REVERB_SERVER_PORT`）と「どこへつなぐか」（`REVERB_HOST` / `REVERB_PORT`）が別の変数で、PHP 側の 8080 とぶつからないよう `.env.example` を 8090 にした（[10 章](10-broadcasting.md#ポート)）
- `BROADCAST_CONNECTION=log` のままだと、チャンネルの認可コールバックが許しても購読は必ず 403 になる。PHP の null ブロードキャスタは認可そのものをしない（[10 章](10-broadcasting.md#違いと理由)）

## v0.2.0 に無かったもの

意図して外しているのか、まだ無いだけなのかは、同梱ドキュメントからは分からないもの。このリポジトリでどうしたかを書いておく。

| 無かったもの | PHP では | このリポジトリの Go では | 章 |
| --- | --- | --- | --- |
| ソフトデリート | `SoftDeletes` | `deleted_at` 列と自前のスコープ・action | [01](01-models.md#ソフトデリート) |
| `migrate:rollback`（`down`） | マイグレーションの `down()` | 前に進むだけ。開発中は `migrate:fresh` | [01](01-models.md#違いと理由) |
| Sanctum に当たるもの | `install:api` | `api_tokens` とリクエストガードを自前で | [09](09-json-api.md#トークン認証-用意されているのはリクエストガードまで) |
| API Resource | `JsonResource`、`whenLoaded` | 出す項目の構造体と詰め替える関数 | [09](09-json-api.md#レスポンスの形-構造体と-json-タグ) |
| 名前付きのレートリミッター | `RateLimiter::for('api', ...)` | ルートにミドルウェアの値をそのまま | [09](09-json-api.md#ルートとレート制限-1) |
| SMTP のメーラー | Mailpit に送れる | `log` メーラー（組み込みは resend・ses・log・failover） | [06](06-events-queues-mail.md#キューとメールの設定-1) |
| スケジュールのタイムゾーン | `->timezone(...)` | UTC で書く | [07](07-scheduler-and-commands.md#スケジュール-1) |
| Wayfinder（ルートから TS の関数を作る） | `ProjectController.update.form(project)` | URL を文字列で書く | [03](03-crud-and-policy.md#画面inertia--react) |
| `make:model` などの雛形コマンド | `make:controller` など多数 | `make:command` / `make:job` / `make:migration` 以外は手で書く | [cheatsheet](cheatsheet.md#コマンドartisan--laravel) |
| `tinker` | `artisan tinker` | テストで確かめる | [01](01-models.md#確かめ方) |

逆に、Laravel Go にあって Laravel PHP に無いもの（このリポジトリで使ったもの）:

- **Workflow**: 段階ごとの結果をフレームワークが保存し、落ちても続きから再開する（[11 章](11-workflows-vs-batches.md#workflowdurable-な処理)）
- **`task` パッケージ**: 1 つの処理の中での並行（[11 章](11-workflows-vs-batches.md#go-の並行処理task-パッケージと-php-のキュー)）
- **雛形に入っているブロードキャストと Reverb**（[10 章](10-broadcasting.md#最初から入っている)）
