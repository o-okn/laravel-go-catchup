import { Form, Head, Link } from '@inertiajs/react';
import TaskController from '@/actions/App/Http/Controllers/TaskController';
import { Button } from '@/components/ui/button';
import {
    dueDate,
    priorityLabel,
    statuses,
    statusLabel,
} from '@/lib/task-labels';
import { index as projectsIndex } from '@/routes/projects';
import { edit, index } from '@/routes/projects/tasks';
import type { Project, Task } from '@/types';

type Props = {
    project: Project;
    task: Task;
};

export default function TaskShow({ project, task }: Props) {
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
            </div>
        </>
    );
}

TaskShow.layout = {
    breadcrumbs: [{ title: 'Projects', href: projectsIndex() }],
};
