# 08. タスクへの添付ファイル: ストレージ・アップロード・ダウンロード

## やりたいこと

- タスクにファイルを添付する。**1 ファイル 10MB まで、画像（JPEG / PNG / GIF / WebP）と PDF だけ**
- 保存先は **local ディスク（公開しない）**。ブラウザから直接は取れず、ダウンロードはアプリを通して「そのプロジェクトのメンバーか」を確かめてから返す
- タスクを消したら添付も消す（ソフトデリートとの関係は[下](#タスクを消したら添付はどうなるか)）

```
アップロード: <input type="file"> → multipart で POST → 認可 → 検証（中身で種類を判定・サイズ）
  → ランダムな名前で local ディスクに保存 → attachments に 1 行（元のファイル名・パス・種類・サイズ・アップロードした人）
ダウンロード: GET .../attachments/{id} → 認可（非メンバーは 404）→ ディスクから読んで Content-Disposition: attachment で返す
```

ルートは両方とも同じ形:

| 操作 | メソッドとパス | ルート名 |
| --- | --- | --- |
| アップロード | `POST /projects/{project}/tasks/{task}/attachments` | `projects.tasks.attachments.store` |
| ダウンロード | `GET /projects/{project}/tasks/{task}/attachments/{attachment}` | `projects.tasks.attachments.show` |

テーブル `attachments`: `task_id`（タスクが物理削除されたら行も消える）、`user_id`（アップロードした人。退会したら `null` にして添付は残す）、`name`（ブラウザが送った元のファイル名。表示とダウンロード時の名前にだけ使う）、`path`（ディスク上のパス。JSON には出さない）、`mime_type`、`size`（バイト）。

## Laravel（PHP）ではこう

### ディスク

[`config/filesystems.php`](../php/config/filesystems.php) の既定のまま。既定のディスクは `local`（`storage/app/private`）で、公開用の `public`（`storage/app/public`、`/storage` で配信）とは別。`local` は `'serve' => true` なので `/storage/...` のルートがあるが、**署名付きの一時 URL（`Storage::temporaryUrl()`）にしか応えない**。今回は一時 URL を使わず、コントローラーから返す。

保存したファイルは `storage/app/private/attachments/` に入り、`storage/app/private/.gitignore`（`*`）でコミットされない。

### 検証: Form Request の `file` / `mimes` / `max`

`sail artisan make:request StoreAttachmentRequest` で作った [`app/Http/Requests/StoreAttachmentRequest.php`](../php/app/Http/Requests/StoreAttachmentRequest.php):

```php
public function authorize(): Response
{
    /** @var Project $project */
    $project = $this->route('project');

    return Gate::inspect('view', $project);
}

public function rules(): array
{
    return [
        'file' => ['required', 'file', 'mimes:jpg,jpeg,png,gif,webp,pdf', 'max:10240'],
    ];
}
```

- `mimes` は**ファイルの中身から推定した MIME 型**（PHP の fileinfo）を拡張子に直して比べる。名前を `x.pdf` にしたテキストは通らない。SVG はスクリプトを含められるので入れていない
- `max:10240` はファイルでは**キロバイト**（10MB = 10240KB）
- 認可はコメントと同じく `Gate::inspect('view', $project)`（非メンバーは 404）。Form Request は検証より先に `authorize` を呼ぶ
- PHP 自体の上限（`upload_max_filesize` / `post_max_size`）が 10MB より小さいと、検証に届く前に落ちる。Sail のイメージはどちらも 100M

### 保存とダウンロード: `store` と `Storage::download`

`sail artisan make:controller AttachmentController` で作った [`app/Http/Controllers/AttachmentController.php`](../php/app/Http/Controllers/AttachmentController.php):

```php
public function store(StoreAttachmentRequest $request, Project $project, Task $task): RedirectResponse
{
    /** @var UploadedFile $file */
    $file = $request->file('file');
    $path = $file->store('attachments');
    // ...
    $task->attachments()->create([
        'user_id' => $request->user()->id,
        'name' => $file->getClientOriginalName(),
        'path' => $path,
        'mime_type' => $file->getMimeType(),
        'size' => $file->getSize(),
    ]);
    // 行の作成に失敗したら Storage::delete($path) してから投げ直す
}

public function show(Project $project, Task $task, Attachment $attachment): StreamedResponse
{
    Gate::authorize('view', $project);

    return Storage::download($attachment->path, $attachment->name);
}
```

- `$file->store('attachments')` は既定のディスクにランダムな 40 文字の名前（拡張子は中身から推定）で保存し、パスを返す。**元のファイル名をパスに使わない**（他人のファイルを上書きされる・`../` を混ぜられる）
- `getClientOriginalName()` はブラウザが送った名前。信用せず、表示とダウンロード名にだけ使う。`getMimeType()` は中身から推定した型
- ルートは `Route::resource('projects.tasks.attachments', ...)->only(['store', 'show'])->scoped()`。`scoped()` で「そのプロジェクトのタスク」「そのタスクの添付」だけがバインドされ、他のタスクの添付 ID を混ぜると 404。ゴミ箱のタスクも `SoftDeletes` で 404
- `Storage::download` は `Content-Disposition: attachment; filename=...` を付けてストリームで返す

### 消す: モデルイベント

[`app/Models/Attachment.php`](../php/app/Models/Attachment.php) で、行を消したらファイルも消す:

```php
protected static function booted(): void
{
    static::deleted(function (Attachment $attachment) {
        Storage::delete($attachment->path);
    });
}
```

タスクとプロジェクトのほうから、この `delete()` を 1 件ずつ呼ぶ（[`Task.php`](../php/app/Models/Task.php)、[`Project.php`](../php/app/Models/Project.php)）:

```php
// Task: ゴミ箱に入れる（delete）では何もしない。完全に消す（forceDelete）ときだけ
static::forceDeleting(function (Task $task) {
    $task->attachments()->get()->each->delete();
});

// Project: ゴミ箱のタスクの添付も含めて消す
static::deleting(function (Project $project) {
    Attachment::whereIn('task_id', $project->tasks()->withTrashed()->select('id'))
        ->get()
        ->each->delete();
});
```

DB の外部キー（`cascadeOnDelete`）で行は消えるが、**DB のカスケードではモデルイベントが起きない**ので、ファイルは残ってしまう。だから行が消える前に Eloquent で 1 件ずつ消す。

## Laravel Go ではこう

### ディスク

設定は書いていない。既定のディスクは `FILESYSTEM_DISK=local`（`.env.example`）で、`local` は `storage/app/private`。Laravel Go の `local` には `/storage/private/local` のマウントがあるが `Public` ではないので、**一時 URL（`storage.TemporaryURL`）以外では配信されない**（`filesystem.md#the-public-disk`）。保存先は PHP と同じく `storage/app/private/attachments/` で、`storage/app/private/.gitignore` でコミットされない。

### 検証: `*web.Upload` と `rule.Mimes` / `rule.Max`

[`handlers/attachments/attachments.go`](../go/handlers/attachments/attachments.go):

```go
type NewAttachment struct {
	File *web.Upload `json:"file"`
}

func (f *NewAttachment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes("jpg", "png", "gif", "webp", "pdf"), rule.Max(10*1024)),
	)
}
```

- アップロードは入力構造体の `*web.Upload` フィールドで受ける。`r.File(...)` のような取り出し方はない（`requests.md#files`）。ファイルが来なければ `nil`
- `rule.Mimes` も**中身のバイト**で判定する。拡張子で書いても MIME 型（`"application/pdf"`、`"image/*"`）で書いてもよい。`jpg` と `jpeg` は同じ扱い。`rule.Image` は BMP も通すので使っていない
- `rule.Max(10*1024)` はファイルではキロバイト（PHP と同じ）
- **リクエスト全体の上限**: multipart は既定で 16MiB、ファイル 20 個まで。超えるとハンドラーより前に 413（`routing.md#request-limits`）。10MB のファイルは収まるので変えていない。もっと大きくするならルートに `.Limits(web.Limits{Uploads: ...})`
- 認可 → 検証の順。`viewableTask(r)`（プロジェクトの view を確かめてからタスクを引く）は tasks / comments / tasktags と同じものをこのパッケージにも複製した

### 保存: `Upload.Store` と action

保存と行の作成は [`actions/attachments.go`](../go/actions/attachments.go) の `AttachFile`:

```go
func AttachFile(ctx context.Context, task *models.Task, uploader *models.User, upload *web.Upload) (models.Attachment, error) {
	path, err := upload.Store(ctx, storage.From(ctx), "attachments")
	if err != nil {
		return models.Attachment{}, fmt.Errorf("store attachment: %w", err)
	}

	attachment := models.Attachment{
		TaskID:   task.ID,
		UserID:   &uploader.ID,
		Name:     upload.Name,
		Path:     path,
		MimeType: upload.ContentType(),
		Size:     upload.Size,
	}
	if err := model.Create(ctx, &attachment); err != nil {
		deleteFiles(ctx, []string{path})

		return attachment, err
	}

	return attachment, nil
}
```

- `upload.Store(ctx, disk, dir)` はランダムな 40 文字＋中身から決めた拡張子で保存し、パスを返す。ディスクは引数で渡す（`storage.From(ctx)` が既定のディスク、`storage.Use("s3")` で名前指定）
- `upload.Name` はブラウザが送った名前（ディレクトリ部分は落としてある）。`upload.ContentType()` / `Extension()` は中身から判定
- モデルの `Path` は `json:"-"` で画面に出さない（PHP は `#[Hidden(['path'])]`）

### ダウンロード: `web.DiskDownload`

```go
func Show(r *web.Request) *web.Response {
	_, task, err := viewableTask(r)
	if err != nil {
		return web.Fail(err)
	}

	attachment, err := model.Related[models.Attachment](&task, "attachments").FromRoute(r, "attachment")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r), attachment.Path, attachment.Name)
}
```

- `model.Related(&task, "attachments").FromRoute(...)` で「このタスクの添付」だけを探す（PHP の `scoped()` に当たる）
- `web.DiskDownload` は `Content-Disposition: attachment` を付けてストリームで返し、ファイルが無ければ 404。`X-Content-Type-Options: nosniff` と `Content-Security-Policy: sandbox` も付く。画面に表示したいとき（画像のプレビューなど）は `web.DiskFile`（inline）

### 消す: action で明示的に

プロジェクトの削除は `model.Delete` を直接呼ぶのをやめ、`actions.DeleteProject` を通す:

```go
func DeleteProject(ctx context.Context, project *models.Project) error {
	tasks := model.Query[models.Task]().WhereEq("project_id", project.ID).Select("id")

	paths, err := model.Query[models.Attachment]().WhereIn("task_id", tasks).Pluck[string](ctx, "path")
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, project); err != nil {
		return err
	}

	deleteFiles(ctx, paths)

	return nil
}
```

- 行は DB のカスケード（projects → tasks → attachments）で消える。ファイルのパスは**消す前に**読んでおき、行が消えてからファイルを消す
- `tasks` には `UntrashedTasks` を付けていないので、ゴミ箱のタスクの添付も対象
- ファイルの削除に失敗しても `laravel.Report` するだけでリクエストは成功にする（行はもう無いので、残るのは参照されないファイル）

## 違いと理由

| | Laravel（PHP） | Laravel Go |
| --- | --- | --- |
| アップロードの受け取り | `$request->file('file')`（`UploadedFile`） | 入力構造体の `*web.Upload` フィールド |
| 種類の検証 | `'mimes:jpg,png,...'`（中身から推定） | `rule.Mimes("jpg", "png", ...)`（中身から判定） |
| サイズの検証 | `'max:10240'`（KB） | `rule.Max(10*1024)`（KB） |
| リクエストの上限 | php.ini の `upload_max_filesize` / `post_max_size` | ルートごとの `Limits`（既定 16MiB） |
| 保存 | `$file->store('attachments')` | `upload.Store(ctx, storage.From(ctx), "attachments")` |
| ダウンロード | `Storage::download($path, $name)` | `web.DiskDownload(storage.From(r), path, name)` |
| 子の絞り込み | `->scoped()` のルートモデルバインディング | `model.Related(&task, "attachments").FromRoute(...)` |
| 消したらファイルも消す | モデルイベント（`deleted` / `forceDeleting` / `deleting`） | action（`DeleteProject`）で明示的に |
| テスト | `Storage::fake()` | `tests.New(t, laraveltest.FakeDisk())` |

- **ファイルの後始末の書き場所**: PHP はモデルイベントに書くのが Laravel の標準で、`$project->delete()` を呼ぶ場所がどこであっても効く。代わりに「どこで何が消えるか」がコントローラーからは見えない。Laravel Go にもモデルのフック（`Deleting(ctx)`、削除の前に同じトランザクションの中で走る）とイベント（`model.Deleted[M]`、コミットの後にリスナーが走る）がある（`models.md#hooks`、`#events`）。ただ、フックはファイルを行より先に消すことになり、イベントの時点ではカスケードで添付の行が消えていてパスが読めない。どちらもタスクや添付がカスケードで消える分には走らない。そこで「パスを読む → 行を消す → ファイルを消す」の手順を action に並べた（`writing-laravel-go-apps` スキルの「何度も使う複数手順の操作は `actions/` の関数に」にも合う）。`model.Delete(r, &project)` を直接呼ぶ場所を新しく作るとファイルが残る、というのが Go 側の注意点
- **順番**: Go は「行を消してからファイルを消す」。PHP の `deleting` / `forceDeleting` は行が消える前に走るので「ファイルを先に消す」になり、そのあと行の削除が失敗するとファイルだけ無い添付が残りうる。PHP で順番を揃えるならトランザクションと `DB::afterCommit` を組み合わせるが、標準の書き方から外れるのでそのままにした
- **ファイルの種類**: どちらも拡張子や `Content-Type` ヘッダーではなく中身で判定する。ただ PHP の `UploadedFile::fake()->create('x.pdf')` は**名前から**型を返すので、種類の検証をテストするには本物のファイルを作って渡す（下の「テスト」）

### タスクを消したら添付はどうなるか

タスクの削除は[ソフトデリート](01-models.md)（ゴミ箱に入れるだけで、戻せる）。そこで:

- **ゴミ箱に入れたとき**: 添付の行もファイルも**残す**。ゴミ箱のタスクはルートで 404 になるので、添付もダウンロードできなくなる。戻せば（`restore()` / `actions.RestoreTask`）そのまま見られる
- **完全に消したとき**: 添付の行とファイルを消す。PHP は `forceDelete()` で `forceDeleting` イベント。Go には今のところタスクを完全に消す操作がない（`model.Delete` を呼ぶ場所がない）ので、その操作を足すときに `deleteFiles` と同じ後始末を入れる
- **プロジェクトを消したとき**: タスクは DB のカスケードで物理削除されるので、ゴミ箱のタスクの分も含めて添付のファイルを消す

「消したら即座にファイルも消える」ほうが分かりやすいが、ゴミ箱から戻したタスクの添付が消えているほうが困るので、ソフトデリートの意味（戻せる）に合わせた。

### アカウントを消したとき（PHP だけ）

PHP にはアカウントの削除（設定画面）がある。オーナーだったプロジェクトは DB のカスケード（`projects.owner_id`）で消えるため、`Project` の `deleting` イベントが起きず、**添付のファイルが残る**。アップロードした人が消えるだけなら `user_id` が `null` になり、添付はタスクに残る（画面は「Deleted user」）。

## S3 に切り替えるとき

コードは既定のディスク（PHP の `Storage::` / Go の `storage.From(ctx)`）しか使っていないので、**ディスクの設定を変えるだけ**で保存先が S3 になる。

### Laravel（PHP）

1. `sail composer require league/flysystem-aws-s3-v3 "^3.0"`（S3 ドライバの Flysystem アダプタ。今のリポジトリには入っていない）
2. `.env` に `FILESYSTEM_DISK=s3` と `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` / `AWS_DEFAULT_REGION` / `AWS_BUCKET`（MinIO などは `AWS_ENDPOINT` と `AWS_USE_PATH_STYLE_ENDPOINT=true`）
3. バケットは非公開のままにする

`Storage::download` は S3 からアプリを通してストリームで返すので、認可はそのまま効く。大きなファイルでアプリを通したくなければ、認可したあと `redirect(Storage::temporaryUrl($path, now()->addMinutes(5), ['ResponseContentDisposition' => ...]))` で S3 の署名付き URL に飛ばす。

### Laravel Go

1. 依存は足さない（Laravel Go が S3 への署名を自前で持っている。AWS SDK は要らない）
2. `.env` に `FILESYSTEM_DISK=s3` と `AWS_*`（`AWS_BUCKET` を設定すると `s3` ディスクが現れる）。EC2 / ECS ならキーを書かずに IAM ロールでもよい（`filesystem.md#aws-credentials`）
3. バケットは非公開のままにする

`web.DiskDownload` は S3 でもアプリを通してストリームで返す。署名付き URL に飛ばすなら、認可したあと `storage.TemporaryURL(r, path, 5*time.Minute)` を `web.Redirect` する。

### 両方に共通

- **既にあるファイルの移行**: ディスクを切り替えても `storage/app/private/attachments/` のファイルは S3 に移らない。`path` は相対パスなので、ファイルを同じキーでバケットに上げれば行はそのまま使える。Go には移行中に「S3 になければ local から読む」読み通しディスク（`config.ReadThroughDisk{Primary: "s3", Fallback: "local"}`）がある
- **テスト**: どちらもフェイクのディスクに差し替えるので、テストは変えなくてよい（Go の `FakeDisk` は `s3` も一時ディレクトリにする）
- 複数台・コンテナで動かすなら local ディスクは台ごとに別物になるので、S3（など共有のストレージ）にするのが前提

## テスト

### Laravel（PHP）

[`tests/Feature/AttachmentTest.php`](../php/tests/Feature/AttachmentTest.php):

- `beforeEach` で `Storage::fake()`。既定のディスクが一時ディレクトリに差し替わり、`Storage::assertExists($path)` / `assertMissing` で確かめる
- 画像は `UploadedFile::fake()->image('diagram.png', 32, 32)`（GD で本物の PNG を作る）
- **種類とサイズの検証には本物のファイルを使う。** `UploadedFile::fake()->create('x.pdf', ...)` は MIME 型を名前から返すので、中身がテキストでも `mimes:pdf` を通ってしまう。ヘルパー `uploadWithContent($name, $content)` で一時ファイルを書いて `new UploadedFile($path, $name, null, null, true)` にする。PDF は `%PDF-1.4` で始めて空白で埋めた `fakePdf($name, $bytes)`
- サイズは 10MB + 1 バイトで落ち、ちょうど 10MB は通ることを見る
- ダウンロードは `->assertDownload('minutes.pdf')` と `Content-Type`
- 非メンバーはアップロードもダウンロードも 404、他のタスクの添付 ID は 404、ゴミ箱のタスクの添付は 404 だがファイルは残り、`restore()` で戻る、`forceDelete()` でファイルが消える、プロジェクトを消すとゴミ箱のタスクの分も含めてファイルが消え、他のプロジェクトの分は残る
- グローバル関数 `uploadWithContent` / `fakePdf` / `attachTo` を足した（Pest でファイル間共有なので再定義しない）

### Laravel Go

[`tests/feature/attachments_test.go`](../go/tests/feature/attachments_test.go):

- `tests.New(t, laraveltest.FakeDisk())` で既定のディスクをテストごとの一時ディレクトリに差し替え、`client.Disk("local").AssertExists(path)` / `AssertMissing`
- 送るのは `client.Upload(path, nil, webtest.File{...})`。画像は `webtest.FakeImage("file", "diagram.png", 32, 32)`（本物の PNG）。`webtest.FakeFile` は中身がゼロ埋めで `rule.Mimes` を通らないので、PDF は `fakePDF(name, size)`（`%PDF-1.4` で始めて空白で埋める）を自分で作る
- ダウンロードは `.AssertDownload("minutes.pdf").AssertHeader("Content-Type", "application/pdf")`
- 確かめる組み合わせは PHP と同じ（Go にはタスクを完全に消す操作がないので、その分はない）。`onlyAttachment` / `allAttachments` / `attachmentsPath` / `attachmentPath` / `fakePDF` を足した

## 確かめ方

```sh
# Go（go/ で docker compose up -d --wait、go run . migrate してから）
cd go && go test ./tests/feature -run 'Attach|PDF|Trashed|DeletingAProject'

# PHP
cd php && ./vendor/bin/sail artisan migrate && ./vendor/bin/sail artisan test --filter=Attachment
```

手で: タスクの詳細画面の「Attachments」から画像か PDF を選んで Upload → 一覧のファイル名をクリックするとダウンロードされる。テキストや 10MB を超えるファイルはエラーが出る。保存されたファイルは `storage/app/private/attachments/` にある（コミットされない）。

## 読むファイル

- Go: [`handlers/attachments/attachments.go`](../go/handlers/attachments/attachments.go)、[`actions/attachments.go`](../go/actions/attachments.go)、[`models/attachment.go`](../go/models/attachment.go)、[`database/migrations/2026_12_08_000007_create_attachments_table.go`](../go/database/migrations/2026_12_08_000007_create_attachments_table.go)、[`handlers/projects/projects.go`](../go/handlers/projects/projects.go)（`Destroy`）、[`resources/js/pages/tasks/Show.tsx`](../go/resources/js/pages/tasks/Show.tsx)、[`tests/feature/attachments_test.go`](../go/tests/feature/attachments_test.go)
- PHP: [`app/Http/Controllers/AttachmentController.php`](../php/app/Http/Controllers/AttachmentController.php)、[`app/Http/Requests/StoreAttachmentRequest.php`](../php/app/Http/Requests/StoreAttachmentRequest.php)、[`app/Models/Attachment.php`](../php/app/Models/Attachment.php)、[`app/Models/Task.php`](../php/app/Models/Task.php)、[`app/Models/Project.php`](../php/app/Models/Project.php)、[`database/migrations/2026_12_07_183221_create_attachments_table.php`](../php/database/migrations/2026_12_07_183221_create_attachments_table.php)、[`resources/js/pages/tasks/show.tsx`](../php/resources/js/pages/tasks/show.tsx)、[`tests/Feature/AttachmentTest.php`](../php/tests/Feature/AttachmentTest.php)
- Laravel Go のドキュメント（`go.laravel.com` に同梱）: `filesystem.md`（`#configuration`、`#the-public-disk`、`#s3-compatible-disks`、`#read-through-disks`、`#downloading-files`、`#temporary-urls`、`#file-uploads`、`#testing`）、`requests.md#files`、`validation.md#files`、`routing.md#request-limits`、`testing.md#uploading-files`
