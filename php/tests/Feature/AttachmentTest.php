<?php

use App\Models\Attachment;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Inertia\Testing\AssertableInertia as Assert;

uses(RefreshDatabase::class);

beforeEach(function () {
    Storage::fake();
});

/**
 * An upload whose type is sniffed from its bytes, unlike UploadedFile::fake(),
 * which reports the type its name implies.
 */
function uploadWithContent(string $name, string $content): UploadedFile
{
    $path = tempnam(sys_get_temp_dir(), 'upload');
    file_put_contents($path, $content);

    return new UploadedFile($path, $name, null, null, true);
}

function fakePdf(string $name, int $bytes): UploadedFile
{
    return uploadWithContent($name, str_pad("%PDF-1.4\n", $bytes));
}

function attachTo(Task $task, User $user, UploadedFile $file): Attachment
{
    test()->actingAs($user)
        ->post(route('projects.tasks.attachments.store', [$task->project, $task]), ['file' => $file])
        ->assertSessionHasNoErrors();

    return Attachment::latest('id')->firstOrFail();
}

test('members can attach a file to a task', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = taskIn($project, $owner);

    $this->actingAs($member)
        ->post(route('projects.tasks.attachments.store', [$project, $task]), [
            'file' => UploadedFile::fake()->image('diagram.png', 32, 32),
        ])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]));

    $attachment = Attachment::sole();
    $this->assertDatabaseHas('attachments', [
        'task_id' => $task->id,
        'user_id' => $member->id,
        'name' => 'diagram.png',
        'mime_type' => 'image/png',
    ]);
    Storage::assertExists($attachment->path);

    $this->actingAs($owner)
        ->get(route('projects.tasks.show', [$project, $task]))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page
            ->where('task.attachments.0.name', 'diagram.png')
            ->where('task.attachments.0.user.name', $member->name)
            ->missing('task.attachments.0.path'));
});

test('pdfs can be attached', function () {
    $user = User::factory()->create();
    $task = taskIn(Project::factory()->for($user, 'owner')->create(), $user);

    attachTo($task, $user, fakePdf('spec.pdf', 1024));

    $this->assertDatabaseHas('attachments', ['name' => 'spec.pdf', 'mime_type' => 'application/pdf', 'size' => 1024]);
});

test('only images and pdfs can be attached', function (string $name, string $content) {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->from(route('projects.tasks.show', [$project, $task]))
        ->post(route('projects.tasks.attachments.store', [$project, $task]), [
            'file' => uploadWithContent($name, $content),
        ])
        ->assertSessionHasErrors('file');

    $this->assertDatabaseCount('attachments', 0);
})->with([
    'text' => ['notes.txt', 'plain text'],
    'svg' => ['logo.svg', '<svg xmlns="http://www.w3.org/2000/svg"></svg>'],
    'renamed text' => ['fake.pdf', 'not really a pdf'],
]);

test('an attachment needs a file', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->post(route('projects.tasks.attachments.store', [$project, $task]))
        ->assertSessionHasErrors('file');
});

test('attachments are at most ten megabytes', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->post(route('projects.tasks.attachments.store', [$project, $task]), [
            'file' => fakePdf('large.pdf', 10 * 1024 * 1024 + 1),
        ])
        ->assertSessionHasErrors('file');
    $this->assertDatabaseCount('attachments', 0);

    attachTo($task, $user, fakePdf('limit.pdf', 10 * 1024 * 1024));
    $this->assertDatabaseCount('attachments', 1);
});

test('members can download an attachment', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = taskIn($project, $owner);
    $attachment = attachTo($task, $owner, fakePdf('minutes.pdf', 2048));

    $this->actingAs($member)
        ->get(route('projects.tasks.attachments.show', [$project, $task, $attachment]))
        ->assertOk()
        ->assertDownload('minutes.pdf')
        ->assertHeader('Content-Type', 'application/pdf');
});

test('outsiders cannot attach or download', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $task = taskIn($project, $owner);
    $attachment = attachTo($task, $owner, fakePdf('secret.pdf', 1024));
    $outsider = User::factory()->create();

    $this->actingAs($outsider)
        ->get(route('projects.tasks.attachments.show', [$project, $task, $attachment]))
        ->assertNotFound();
    $this->actingAs($outsider)
        ->post(route('projects.tasks.attachments.store', [$project, $task]), [
            'file' => fakePdf('intruder.pdf', 1024),
        ])
        ->assertNotFound();
    $this->assertDatabaseCount('attachments', 1);
});

test('an attachment is only found under its own task', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $other = Attachment::factory()->for($user)->create();

    $this->actingAs($user)
        ->get(route('projects.tasks.attachments.show', [$project, $task, $other]))
        ->assertNotFound();
});

test('a trashed task keeps its attachments out of reach until restored', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $attachment = attachTo($task, $user, fakePdf('draft.pdf', 1024));

    $this->actingAs($user)->delete(route('projects.tasks.destroy', [$project, $task]));

    $this->actingAs($user)
        ->get(route('projects.tasks.attachments.show', [$project, $task, $attachment]))
        ->assertNotFound();
    $this->assertModelExists($attachment);
    Storage::assertExists($attachment->path);

    $task->refresh()->restore();
    $this->actingAs($user)
        ->get(route('projects.tasks.attachments.show', [$project, $task, $attachment]))
        ->assertOk();
});

test('force deleting a task deletes its attachment files', function () {
    $user = User::factory()->create();
    $task = taskIn(Project::factory()->for($user, 'owner')->create(), $user);
    $attachment = attachTo($task, $user, fakePdf('old.pdf', 1024));

    $task->forceDelete();

    $this->assertModelMissing($attachment);
    Storage::assertMissing($attachment->path);
});

test('deleting a project deletes its attachment files', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $task = taskIn($project, $owner);
    $trashed = taskIn($project, $owner);
    $elsewhere = taskIn(Project::factory()->for($owner, 'owner')->create(), $owner);
    $kept = attachTo($task, $owner, fakePdf('a.pdf', 1024));
    $inTrash = attachTo($trashed, $owner, fakePdf('b.pdf', 1024));
    $unrelated = attachTo($elsewhere, $owner, fakePdf('c.pdf', 1024));
    $trashed->delete();

    $this->actingAs($owner)
        ->delete(route('projects.destroy', $project))
        ->assertRedirect(route('projects.index'));

    Storage::assertMissing($kept->path);
    Storage::assertMissing($inTrash->path);
    Storage::assertExists($unrelated->path);
    $this->assertDatabaseCount('attachments', 1);
});
