import { Form, Head, Link, usePage } from '@inertiajs/react';
import AttachmentController from '@/actions/App/Http/Controllers/AttachmentController';
import CommentController from '@/actions/App/Http/Controllers/CommentController';
import TagController from '@/actions/App/Http/Controllers/TagController';
import TaskController from '@/actions/App/Http/Controllers/TaskController';
import TaskTagController from '@/actions/App/Http/Controllers/TaskTagController';
import InputError from '@/components/input-error';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
    dueDate,
    priorityLabel,
    statuses,
    statusLabel,
} from '@/lib/task-labels';
import { index as projectsIndex } from '@/routes/projects';
import { edit, index } from '@/routes/projects/tasks';
import type { Project, Tag, Task } from '@/types';

type Props = {
    project: Project;
    task: Task;
    tags: Tag[];
};

export default function TaskShow({ project, task, tags }: Props) {
    const { auth } = usePage().props;
    const taskTagIds = new Set((task.tags ?? []).map((tag) => tag.id));
    const comments = task.comments ?? [];
    const attachments = task.attachments ?? [];

    return (
        <>
            <Head title={task.title} />
            <div className="flex flex-col gap-6 p-4">
                <Link
                    href={index(project)}
                    className="text-sm text-muted-foreground underline underline-offset-4"
                >
                    {project.name} tasks
                </Link>
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="space-y-1">
                        <h1 className="text-xl font-semibold tracking-tight">
                            {task.title}
                        </h1>
                        {task.body && (
                            <p className="text-sm whitespace-pre-line text-muted-foreground">
                                {task.body}
                            </p>
                        )}
                    </div>
                    <div className="flex items-center gap-2">
                        <Button variant="outline" asChild>
                            <Link href={edit({ project, task })}>Edit</Link>
                        </Button>
                        <Form
                            {...TaskController.destroy.form({ project, task })}
                            onBefore={() => confirm(`Delete ${task.title}?`)}
                        >
                            {({ processing }) => (
                                <Button
                                    variant="destructive"
                                    disabled={processing}
                                >
                                    Delete
                                </Button>
                            )}
                        </Form>
                    </div>
                </div>

                <div
                    role="group"
                    aria-label="Status"
                    className="flex flex-wrap gap-2"
                >
                    {statuses.map((status) => (
                        <Form
                            key={status.value}
                            {...TaskController.update.form.patch({
                                project,
                                task,
                            })}
                            options={{ preserveScroll: true }}
                        >
                            {({ processing }) => (
                                <>
                                    <input
                                        type="hidden"
                                        name="status"
                                        value={status.value}
                                    />
                                    <Button
                                        variant={
                                            status.value === task.status
                                                ? 'default'
                                                : 'outline'
                                        }
                                        size="sm"
                                        aria-current={
                                            status.value === task.status
                                                ? 'true'
                                                : undefined
                                        }
                                        disabled={
                                            processing ||
                                            status.value === task.status
                                        }
                                    >
                                        {status.label}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ))}
                </div>

                <dl className="grid max-w-xl grid-cols-[max-content_1fr] gap-x-6 gap-y-2 rounded-xl border p-4 text-sm">
                    <dt className="font-medium">Status</dt>
                    <dd>{statusLabel(task.status)}</dd>
                    <dt className="font-medium">Priority</dt>
                    <dd>{priorityLabel(task.priority)}</dd>
                    <dt className="font-medium">Due</dt>
                    <dd>{dueDate(task.due_at) || '—'}</dd>
                    <dt className="font-medium">Assignee</dt>
                    <dd>{task.assignee?.name ?? 'Unassigned'}</dd>
                    <dt className="font-medium">Created by</dt>
                    <dd>{task.creator?.name}</dd>
                </dl>

                <section className="grid max-w-xl gap-3">
                    <h2 className="font-semibold">Tags</h2>
                    {tags.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            This project has no tags yet.
                        </p>
                    ) : (
                        <Form
                            key={[...taskTagIds].join(',')}
                            {...TaskTagController.update.form({
                                project,
                                task,
                            })}
                            options={{ preserveScroll: true }}
                            className="grid gap-2"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-wrap items-center gap-4">
                                        {tags.map((tag) => (
                                            <div
                                                key={tag.id}
                                                className="flex items-center gap-2"
                                            >
                                                <Checkbox
                                                    id={`tag-${tag.id}`}
                                                    name="tag_ids[]"
                                                    value={tag.id}
                                                    defaultChecked={taskTagIds.has(
                                                        tag.id,
                                                    )}
                                                />
                                                <Label
                                                    htmlFor={`tag-${tag.id}`}
                                                >
                                                    {tag.name}
                                                </Label>
                                            </div>
                                        ))}
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            disabled={processing}
                                        >
                                            Save tags
                                        </Button>
                                    </div>
                                    <InputError
                                        message={
                                            Object.entries(errors).find(
                                                ([field]) =>
                                                    field.startsWith('tag_ids'),
                                            )?.[1]
                                        }
                                    />
                                </>
                            )}
                        </Form>
                    )}
                    <Form
                        {...TagController.store.form(project)}
                        options={{ preserveScroll: true }}
                        resetOnSuccess
                        className="grid gap-2"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Label htmlFor="name">New tag</Label>
                                <div className="flex gap-2">
                                    <Input
                                        id="name"
                                        name="name"
                                        maxLength={50}
                                        required
                                    />
                                    <Button
                                        variant="outline"
                                        disabled={processing}
                                    >
                                        Create tag
                                    </Button>
                                </div>
                                <InputError message={errors.name} />
                            </>
                        )}
                    </Form>
                </section>

                <section className="grid max-w-xl gap-3">
                    <h2 className="font-semibold">Attachments</h2>
                    {attachments.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            No files attached yet.
                        </p>
                    ) : (
                        <ul className="divide-y rounded-xl border">
                            {attachments.map((attachment) => (
                                <li
                                    key={attachment.id}
                                    className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 text-sm"
                                >
                                    <a
                                        href={
                                            AttachmentController.show({
                                                project,
                                                task,
                                                attachment,
                                            }).url
                                        }
                                        className="min-w-0 font-medium break-all underline underline-offset-4"
                                    >
                                        {attachment.name}
                                    </a>
                                    <span className="text-muted-foreground">
                                        {fileSize(attachment.size)} ·{' '}
                                        {attachment.user?.name ??
                                            'Deleted user'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                    <Form
                        {...AttachmentController.store.form({ project, task })}
                        options={{ preserveScroll: true }}
                        resetOnSuccess
                        className="grid gap-2"
                    >
                        {({ errors, processing, progress }) => (
                            <>
                                <Label htmlFor="file">Attach a file</Label>
                                <Input
                                    id="file"
                                    name="file"
                                    type="file"
                                    accept="image/jpeg,image/png,image/gif,image/webp,application/pdf"
                                    required
                                />
                                <p className="text-xs text-muted-foreground">
                                    Images or PDF, up to 10 MB.
                                </p>
                                <InputError message={errors.file} />
                                <div className="flex items-center gap-3">
                                    <Button disabled={processing}>
                                        Upload
                                    </Button>
                                    {progress && (
                                        <progress
                                            value={progress.percentage}
                                            max={100}
                                            className="w-32"
                                        />
                                    )}
                                </div>
                            </>
                        )}
                    </Form>
                </section>

                <section className="grid max-w-xl gap-3">
                    <h2 className="font-semibold">Comments</h2>
                    {comments.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            No comments yet.
                        </p>
                    ) : (
                        <ul className="divide-y rounded-xl border">
                            {comments.map((comment) => (
                                <li
                                    key={comment.id}
                                    className="grid gap-1 px-4 py-3"
                                >
                                    <div className="flex items-center justify-between gap-4 text-sm">
                                        <span className="font-medium">
                                            {comment.user?.name}
                                        </span>
                                        <span className="flex items-center gap-3 text-muted-foreground">
                                            <time dateTime={comment.created_at}>
                                                {new Date(
                                                    comment.created_at,
                                                ).toLocaleString()}
                                            </time>
                                            {comment.user_id ===
                                                auth.user?.id && (
                                                <Form
                                                    {...CommentController.destroy.form(
                                                        {
                                                            project,
                                                            task,
                                                            comment,
                                                        },
                                                    )}
                                                    options={{
                                                        preserveScroll: true,
                                                    }}
                                                    onBefore={() =>
                                                        confirm(
                                                            'Delete this comment?',
                                                        )
                                                    }
                                                >
                                                    {({ processing }) => (
                                                        <Button
                                                            variant="link"
                                                            size="sm"
                                                            className="h-auto p-0 text-destructive"
                                                            disabled={
                                                                processing
                                                            }
                                                        >
                                                            Delete
                                                        </Button>
                                                    )}
                                                </Form>
                                            )}
                                        </span>
                                    </div>
                                    <p className="text-sm whitespace-pre-line">
                                        {comment.body}
                                    </p>
                                </li>
                            ))}
                        </ul>
                    )}
                    <Form
                        {...CommentController.store.form({ project, task })}
                        options={{ preserveScroll: true }}
                        resetOnSuccess
                        className="grid gap-2"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Label htmlFor="body">Add a comment</Label>
                                <textarea
                                    id="body"
                                    name="body"
                                    rows={3}
                                    maxLength={5000}
                                    required
                                    className="rounded-md border border-input bg-transparent px-3 py-2 text-base shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 md:text-sm"
                                />
                                <InputError message={errors.body} />
                                <div>
                                    <Button disabled={processing}>
                                        Comment
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </>
    );
}

function fileSize(bytes: number): string {
    if (bytes < 1024) {
        return `${bytes} B`;
    }

    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(0)} KB`;
    }

    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

TaskShow.layout = {
    breadcrumbs: [{ title: 'Projects', href: projectsIndex() }],
};
