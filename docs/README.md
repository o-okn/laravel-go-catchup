# docs: Laravel（PHP）と Laravel Go の見比べノート

同じタスク管理アプリを [`go/`](../go/)（Laravel Go、`go.laravel.com` v0.2.0）と [`php/`](../php/)（Laravel 13）で作り、機能ごとに見比べたノート。Go に慣れていて PHP / Laravel にはあまり慣れていない人が読む前提で書いている。

## 読む順番

1. [00 章](00-overview.md)で、2 つの雛形のディレクトリの対応と、リクエストがどこを通るかをそろえる
2. 01 章から 11 章を番号の順に読む。後の章は前の章で作ったもの（モデル、Policy、`actions/`、キュー）を使うので、順に読むとつながる
3. 最後に [differences.md](differences.md) で、章をまたいで出てきた設計の違いをまとめて読む
4. [cheatsheet.md](cheatsheet.md) は書くときの引き表として手元に置く。各行から説明している章へ飛べる

時間がないときは 00 章 → [differences.md](differences.md) → 気になる章、の順でもよい。differences.md の各項目から、その違いに実際に出会った章へリンクしている。

## 章の一覧

| 章 | 機能 | 主に見比べること |
| --- | --- | --- |
| [00. 全体像](00-overview.md) | 雛形のまま | ディレクトリの対応、`bootstrap/app.php` ↔ `bootstrap.Options()`、リクエストの流れ、context に状態を入れる |
| [01. データモデル](01-models.md) | テーブルとモデル | マイグレーション、モデル（列を宣言するか）、enum、リレーション、遅延読み込みの有無、スコープ、ソフトデリート、ファクトリー |
| [02. 認証](02-auth.md) | 登録・ログイン・メール確認 | Fortify ↔ 部品を使って自分で書くハンドラー、ガードとミドルウェア、現在のユーザーの取り方、ログインの回数制限 |
| [03. プロジェクトの CRUD](03-crud-and-policy.md) | プロジェクトとメンバー | resource ルート、コントローラー ↔ ハンドラー、Form Request ↔ 型付きバリデーション、Policy、ルートモデルバインディング |
| [04. タスク](04-tasks.md) | タスクの CRUD・一覧 | 入れ子のルート、クエリの組み立て（`when` / `When`）、ページネーション、部分更新（`sometimes` ↔ `Sometimes[T]`） |
| [05. コメントとタグ](05-relations-and-n-plus-1.md) | コメント・タグ | Eager Loading と N+1、`preventLazyLoading` ↔ 「読まないと空」、件数、`sync`、クエリ数のテスト |
| [06. 担当者への通知](06-events-queues-mail.md) | 担当者が変わったらメール | イベントとリスナー（自動検出 ↔ `listeners.All`）、キュー、モデルをジョブに持たせる、Notification ↔ Mailable |
| [07. 期限のリマインド](07-scheduler-and-commands.md) | 毎朝のまとめメール | コンソールコマンド、スケジューラ（タイムゾーン、`onOneServer` ↔ `OnOneRunner`）、`mail.Queue` が描画するタイミング |
| [08. 添付ファイル](08-storage.md) | アップロード・ダウンロード | ディスク、アップロードの検証、ダウンロード、ファイルの後始末（モデルイベント ↔ action）、S3 への切り替え |
| [09. JSON API](09-json-api.md) | トークンで使う API | Sanctum ↔ 自前のトークンとリクエストガード、API Resource ↔ 構造体、エラーの JSON、レート制限 |
| [10. リアルタイム更新](10-broadcasting.md) | ステータスの変更を配る | ブロードキャスト（Reverb）、チャンネルの認可、Inertia の live props、`toOthers` |
| [11. 週次レポート](11-workflows-vs-batches.md) | 毎週の集計とメール | Laravel Go の Workflow ↔ `Bus::batch`、`task.Map` の並行処理、モデルのフック、失敗からの再開 |
| [早見表](cheatsheet.md) | | ディレクトリ・コマンド・よく使う API の対応。各行から章へ |
| [設計の違い](differences.md) | | Laravel Go が Laravel PHP から変えているところを、このリポジトリで出会った例つきで |

## 各章の形

01 章から 11 章は、だいたい次の順に並んでいる（[CLAUDE.md](../CLAUDE.md) の約束の 5 段に、テスト・確かめ方の節を足した形）。

1. やりたいこと（URL・ルート名・決めたこと）
2. Laravel（PHP）ではこう
3. Laravel Go ではこう
4. 違いと理由
5. テスト・確かめ方
6. 読むファイル（両方のコードへのリンクと、Laravel Go の同梱ドキュメントの節）

コードは抜粋なので、全体は各章のリンクから元のファイルを開いて読む。

## Laravel Go の同梱ドキュメント

各章の「Laravel Go のドキュメント」に書いた `models.md#hooks` のような名前は、`go.laravel.com` のモジュールに入っている Markdown のファイルと節。場所は次のコマンドで分かる。

```sh
cd go && .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
# 例: ~/go/pkg/mod/go.laravel.com@v0.2.0/docs
```

目次はそのディレクトリの `documentation.md`。Web 版は https://laravel.com/go/docs にある（バージョンが違うことがあるので、手元の版と食い違ったら同梱のほうを正とする）。
