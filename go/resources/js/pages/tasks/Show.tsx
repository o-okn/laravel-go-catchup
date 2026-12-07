import { Form, Link, usePage } from '@inertiajs/react';

import InputError from '../../components/InputError';
import { dueDate, priorityLabel, statusLabel, statuses } from '../../components/TaskLabels';
import TextField from '../../components/TextField';
import AppLayout from '../../layouts/AppLayout';
import type { Project, Tag, Task } from '../../types/global';

interface Props {
    project: Project;
    task: Task;
    tags: Tag[];
}

export default function Show({ project, task, tags }: Props) {
    const user = usePage().props.auth.user;
    const tasksPath = `/projects/${project.id}/tasks`;
    const taskPath = `${tasksPath}/${task.id}`;
    const taskTagIds = new Set((task.tags ?? []).map((tag) => tag.id));
    const comments = task.comments ?? [];
    const attachments = task.attachments ?? [];

    return (
        <AppLayout title={task.title}>
            <Link href={tasksPath} className="text-sm underline underline-offset-4">
                {project.name} tasks
            </Link>
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="grid gap-1">
                    <h1 className="text-lg font-semibold text-gray-900">{task.title}</h1>
                    {task.body && <p className="text-sm whitespace-pre-line">{task.body}</p>}
                </div>
                <div className="flex items-center gap-3">
                    <Link
                        href={`${taskPath}/edit`}
                        className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
                    >
                        Edit
                    </Link>
                    <Link
                        href={taskPath}
                        method="delete"
                        as="button"
                        onBefore={() => confirm(`Delete ${task.title}?`)}
                        className="rounded-md border border-red-300 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
                    >
                        Delete
                    </Link>
                </div>
            </div>

            <div role="group" aria-label="Status" className="flex flex-wrap gap-2">
                {statuses.map((status) =>
                    status.value === task.status ? (
                        <span
                            key={status.value}
                            aria-current="true"
                            className="rounded-md border border-gray-900 bg-gray-900 px-3 py-1.5 text-sm text-white"
                        >
                            {status.label}
                        </span>
                    ) : (
                        <Link
                            key={status.value}
                            href={taskPath}
                            method="patch"
                            data={{ status: status.value }}
                            as="button"
                            preserveScroll
                            className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
                        >
                            {status.label}
                        </Link>
                    ),
                )}
            </div>

            <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-2 rounded-md border border-gray-200 bg-white p-4 text-sm">
                <dt className="font-medium text-gray-900">Status</dt>
                <dd>{statusLabel(task.status)}</dd>
                <dt className="font-medium text-gray-900">Priority</dt>
                <dd>{priorityLabel(task.priority)}</dd>
                <dt className="font-medium text-gray-900">Due</dt>
                <dd>{dueDate(task.due_at) || '—'}</dd>
                <dt className="font-medium text-gray-900">Assignee</dt>
                <dd>{task.assignee?.name ?? 'Unassigned'}</dd>
                <dt className="font-medium text-gray-900">Created by</dt>
                <dd>{task.creator?.name}</dd>
            </dl>

            <section className="grid gap-3">
                <h2 className="font-semibold text-gray-900">Tags</h2>
                {tags.length === 0 ? (
                    <p className="text-sm">This project has no tags yet.</p>
                ) : (
                    <Form
                        key={[...taskTagIds].join(',')}
                        action={`${taskPath}/tags`}
                        method="put"
                        options={{ preserveScroll: true }}
                        className="flex flex-wrap items-center gap-3"
                    >
                        {({ errors, processing }) => (
                            <>
                                {tags.map((tag) => (
                                    <label key={tag.id} className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            name="tag_ids[]"
                                            value={tag.id}
                                            defaultChecked={taskTagIds.has(tag.id)}
                                        />
                                        {tag.name}
                                    </label>
                                ))}
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50 disabled:opacity-50"
                                >
                                    Save tags
                                </button>
                                <InputError
                                    message={Object.entries(errors).find(([field]) => field.startsWith('tag_ids'))?.[1]}
                                />
                            </>
                        )}
                    </Form>
                )}
                <Form
                    action={`/projects/${project.id}/tags`}
                    method="post"
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                    className="flex flex-wrap items-start gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="min-w-0 grow">
                                <TextField label="New tag" name="name" maxLength={50} required error={errors.name} />
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="mt-6 rounded-md border border-gray-300 px-3 py-2 text-sm hover:bg-gray-50 disabled:opacity-50"
                            >
                                Create tag
                            </button>
                        </>
                    )}
                </Form>
            </section>

            <section className="grid gap-3">
                <h2 className="font-semibold text-gray-900">Attachments</h2>
                {attachments.length === 0 ? (
                    <p className="text-sm">No files attached yet.</p>
                ) : (
                    <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                        {attachments.map((attachment) => (
                            <li
                                key={attachment.id}
                                className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 text-sm"
                            >
                                <a
                                    href={`${taskPath}/attachments/${attachment.id}`}
                                    className="min-w-0 font-medium break-all text-gray-900 underline underline-offset-4"
                                >
                                    {attachment.name}
                                </a>
                                <span className="text-gray-600">
                                    {fileSize(attachment.size)} · {attachment.user?.name ?? 'Deleted user'}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
                <Form
                    action={`${taskPath}/attachments`}
                    method="post"
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                    className="grid gap-3"
                >
                    {({ errors, processing, progress }) => (
                        <>
                            <div className="grid gap-1.5">
                                <label htmlFor="file" className="text-sm font-medium text-gray-900">
                                    Attach a file
                                </label>
                                <input
                                    id="file"
                                    name="file"
                                    type="file"
                                    accept="image/jpeg,image/png,image/gif,image/webp,application/pdf"
                                    required
                                    className="text-sm"
                                />
                                <p className="text-xs text-gray-600">Images or PDF, up to 10 MB.</p>
                                <InputError message={errors.file} />
                            </div>
                            <div className="flex items-center gap-3">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                                >
                                    Upload
                                </button>
                                {progress && <progress value={progress.percentage} max={100} className="w-32" />}
                            </div>
                        </>
                    )}
                </Form>
            </section>

            <section className="grid gap-3">
                <h2 className="font-semibold text-gray-900">Comments</h2>
                {comments.length === 0 ? (
                    <p className="text-sm">No comments yet.</p>
                ) : (
                    <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                        {comments.map((comment) => (
                            <li key={comment.id} className="grid gap-1 px-4 py-3">
                                <div className="flex items-center justify-between gap-4 text-sm">
                                    <span className="font-medium text-gray-900">{comment.user?.name}</span>
                                    <span className="flex items-center gap-3">
                                        <time dateTime={comment.created_at}>
                                            {new Date(comment.created_at).toLocaleString()}
                                        </time>
                                        {comment.user_id === user?.id && (
                                            <Link
                                                href={`${taskPath}/comments/${comment.id}`}
                                                method="delete"
                                                as="button"
                                                preserveScroll
                                                onBefore={() => confirm('Delete this comment?')}
                                                className="text-red-700 underline underline-offset-4"
                                            >
                                                Delete
                                            </Link>
                                        )}
                                    </span>
                                </div>
                                <p className="text-sm whitespace-pre-line">{comment.body}</p>
                            </li>
                        ))}
                    </ul>
                )}
                <Form
                    action={`${taskPath}/comments`}
                    method="post"
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                    className="grid gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-1.5">
                                <label htmlFor="body" className="text-sm font-medium text-gray-900">
                                    Add a comment
                                </label>
                                <textarea
                                    id="body"
                                    name="body"
                                    rows={3}
                                    maxLength={5000}
                                    required
                                    className="rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                                />
                                <InputError message={errors.body} />
                            </div>
                            <div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                                >
                                    Comment
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </section>
        </AppLayout>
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
