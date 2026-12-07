import { Form, Head, Link } from '@inertiajs/react';
import TaskController from '@/actions/App/Http/Controllers/TaskController';
import Heading from '@/components/heading';
import Pagination from '@/components/pagination';
import { selectClassName } from '@/components/task-fields';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import {
    dueDate,
    priorityLabel,
    statuses,
    statusLabel,
} from '@/lib/task-labels';
import { index as projectsIndex, show as projectShow } from '@/routes/projects';
import { create, show } from '@/routes/projects/tasks';
import type {
    Paginator,
    Project,
    ProjectMember,
    Task,
    TaskStatus,
} from '@/types';

type Filters = {
    status: TaskStatus | null;
    assignee: number | null;
    overdue: boolean;
    sort: '' | 'due_at' | 'priority';
};

type Props = {
    project: Project;
    tasks: Paginator<Task>;
    members: ProjectMember[];
    filters: Filters;
};

export default function TaskIndex({ project, tasks, members, filters }: Props) {
    return (
        <>
            <Head title={`${project.name} tasks`} />
            <div className="flex flex-col gap-4 p-4">
                <div className="flex items-start justify-between gap-4">
                    <div className="space-y-1">
                        <Link
                            href={projectShow(project)}
                            className="text-sm text-muted-foreground underline underline-offset-4"
                        >
                            {project.name}
                        </Link>
                        <Heading title="Tasks" />
                    </div>
                    <Button asChild>
                        <Link href={create(project)}>New task</Link>
                    </Button>
                </div>

                <Form
                    {...TaskController.index.form(project)}
                    className="flex flex-wrap items-end gap-3"
                >
                    <div className="grid gap-2">
                        <Label htmlFor="status">Status</Label>
                        <select
                            id="status"
                            name="status"
                            defaultValue={filters.status ?? ''}
                            className={selectClassName}
                        >
                            <option value="">Any</option>
                            {statuses.map((status) => (
                                <option key={status.value} value={status.value}>
                                    {status.label}
                                </option>
                            ))}
                        </select>
                    </div>
                    <div className="grid gap-2">
                        <Label htmlFor="assignee">Assignee</Label>
                        <select
                            id="assignee"
                            name="assignee"
                            defaultValue={filters.assignee ?? ''}
                            className={selectClassName}
                        >
                            <option value="">Anyone</option>
                            {members.map((member) => (
                                <option key={member.id} value={member.id}>
                                    {member.name}
                                </option>
                            ))}
                        </select>
                    </div>
                    <div className="grid gap-2">
                        <Label htmlFor="sort">Sort</Label>
                        <select
                            id="sort"
                            name="sort"
                            defaultValue={filters.sort}
                            className={selectClassName}
                        >
                            <option value="">Newest</option>
                            <option value="due_at">Due date</option>
                            <option value="priority">Priority</option>
                        </select>
                    </div>
                    <div className="flex h-9 items-center gap-2">
                        <Checkbox
                            id="overdue"
                            name="overdue"
                            value="1"
                            defaultChecked={filters.overdue}
                        />
                        <Label htmlFor="overdue">Overdue only</Label>
                    </div>
                    <Button variant="outline">Apply</Button>
                </Form>

                {tasks.data.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        No tasks match.
                    </p>
                ) : (
                    <ul className="divide-y rounded-xl border">
                        {tasks.data.map((task) => (
                            <li key={task.id}>
                                <Link
                                    href={show({ project, task })}
                                    className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 hover:bg-accent"
                                >
                                    <span className="flex min-w-0 flex-wrap items-center gap-2">
                                        <span className="truncate font-medium">
                                            {task.title}
                                        </span>
                                        {task.tags?.map((tag) => (
                                            <Badge
                                                key={tag.id}
                                                variant="outline"
                                            >
                                                {tag.name}
                                            </Badge>
                                        ))}
                                    </span>
                                    <span className="flex shrink-0 items-center gap-3 text-sm text-muted-foreground">
                                        <Badge variant="secondary">
                                            {statusLabel(task.status)}
                                        </Badge>
                                        <span>
                                            {priorityLabel(task.priority)}
                                        </span>
                                        <span>
                                            {dueDate(task.due_at) ||
                                                'No due date'}
                                        </span>
                                        <span>
                                            {task.assignee?.name ??
                                                'Unassigned'}
                                        </span>
                                        <span>
                                            {task.comments_count ?? 0}{' '}
                                            {task.comments_count === 1
                                                ? 'comment'
                                                : 'comments'}
                                        </span>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}

                <div className="flex flex-wrap items-center justify-between gap-3 text-sm text-muted-foreground">
                    <span>
                        {tasks.total === 0
                            ? 'No tasks'
                            : `${tasks.from}–${tasks.to} of ${tasks.total}`}
                    </span>
                    <Pagination links={tasks.links} />
                </div>
            </div>
        </>
    );
}

TaskIndex.layout = {
    breadcrumbs: [{ title: 'Projects', href: projectsIndex() }],
};
