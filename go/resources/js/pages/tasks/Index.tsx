import { Form, Link } from '@inertiajs/react';

import Pagination from '../../components/Pagination';
import { dueDate, priorityLabel, statusLabel, statuses } from '../../components/TaskLabels';
import AppLayout from '../../layouts/AppLayout';
import type { Paginator, Project, ProjectMember, Task, TaskStatus } from '../../types/global';

interface Filters {
    status: TaskStatus | '';
    assignee: number | null;
    overdue: boolean;
    sort: '' | 'due_at' | 'priority';
}

interface Props {
    project: Project;
    tasks: Paginator<Task>;
    members: ProjectMember[];
    filters: Filters;
}

const control = 'rounded-md border border-gray-300 bg-white px-3 py-2 text-sm focus:border-gray-900 focus:outline-none';

export default function Index({ project, tasks, members, filters }: Props) {
    const tasksPath = `/projects/${project.id}/tasks`;

    return (
        <AppLayout title={`${project.name} tasks`}>
            <Link href={`/projects/${project.id}`} className="text-sm underline underline-offset-4">
                {project.name}
            </Link>
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-lg font-semibold text-gray-900">Tasks</h1>
                <Link href={`${tasksPath}/create`} className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white">
                    New task
                </Link>
            </div>

            <Form action={tasksPath} method="get" className="flex flex-wrap items-end gap-3">
                <label className="grid gap-1.5 text-sm font-medium text-gray-900">
                    Status
                    <select name="status" defaultValue={filters.status} className={control}>
                        <option value="">Any</option>
                        {statuses.map((status) => (
                            <option key={status.value} value={status.value}>
                                {status.label}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="grid gap-1.5 text-sm font-medium text-gray-900">
                    Assignee
                    <select name="assignee" defaultValue={filters.assignee ?? ''} className={control}>
                        <option value="">Anyone</option>
                        {members.map((member) => (
                            <option key={member.id} value={member.id}>
                                {member.name}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="grid gap-1.5 text-sm font-medium text-gray-900">
                    Sort
                    <select name="sort" defaultValue={filters.sort} className={control}>
                        <option value="">Newest</option>
                        <option value="due_at">Due date</option>
                        <option value="priority">Priority</option>
                    </select>
                </label>
                <label className="flex items-center gap-2 py-2 text-sm font-medium text-gray-900">
                    <input type="checkbox" name="overdue" value="1" defaultChecked={filters.overdue} />
                    Overdue only
                </label>
                <button type="submit" className="rounded-md border border-gray-300 px-3 py-2 text-sm hover:bg-gray-50">
                    Apply
                </button>
            </Form>

            {tasks.data.length === 0 ? (
                <p className="text-sm">No tasks match.</p>
            ) : (
                <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                    {tasks.data.map((task) => (
                        <li key={task.id}>
                            <Link
                                href={`${tasksPath}/${task.id}`}
                                className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 hover:bg-gray-50"
                            >
                                <span className="flex min-w-0 flex-wrap items-center gap-2">
                                    <span className="truncate font-medium text-gray-900">{task.title}</span>
                                    {task.tags?.map((tag) => (
                                        <span key={tag.id} className="rounded-full bg-gray-100 px-2 py-0.5 text-xs">
                                            {tag.name}
                                        </span>
                                    ))}
                                </span>
                                <span className="flex shrink-0 gap-3 text-sm">
                                    <span>{statusLabel(task.status)}</span>
                                    <span>{priorityLabel(task.priority)}</span>
                                    <span>{dueDate(task.due_at) || 'No due date'}</span>
                                    <span>{task.assignee?.name ?? 'Unassigned'}</span>
                                    <span>
                                        {task.comments_count ?? 0} {task.comments_count === 1 ? 'comment' : 'comments'}
                                    </span>
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                <span>{tasks.total === 0 ? 'No tasks' : `${tasks.from}–${tasks.to} of ${tasks.total}`}</span>
                <Pagination links={tasks.links} />
            </div>
        </AppLayout>
    );
}
