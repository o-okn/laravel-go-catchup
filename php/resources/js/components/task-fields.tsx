import InputError from '@/components/input-error';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { dueDate, priorities, statuses } from '@/lib/task-labels';
import type { ProjectMember, Task } from '@/types';

type Field =
    | 'title'
    | 'body'
    | 'status'
    | 'priority'
    | 'due_at'
    | 'assignee_id';

// A native select, because the starter kit's Radix Select can't hold the empty "Unassigned" value.
export const selectClassName =
    'h-9 rounded-md border border-input bg-transparent px-3 py-1 text-base shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 md:text-sm';

export default function TaskFields({
    task,
    members,
    errors,
}: {
    task?: Task;
    members: ProjectMember[];
    errors: Partial<Record<Field, string>>;
}) {
    return (
        <>
            <div className="grid gap-2">
                <Label htmlFor="title">Title</Label>
                <Input
                    id="title"
                    name="title"
                    required
                    defaultValue={task?.title}
                />
                <InputError message={errors.title} />
            </div>

            <div className="grid gap-2">
                <Label htmlFor="body">Description</Label>
                <textarea
                    id="body"
                    name="body"
                    rows={4}
                    defaultValue={task?.body ?? ''}
                    className="rounded-md border border-input bg-transparent px-3 py-2 text-base shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 md:text-sm"
                />
                <InputError message={errors.body} />
            </div>

            <div className="grid gap-6 sm:grid-cols-2">
                <div className="grid gap-2">
                    <Label htmlFor="status">Status</Label>
                    <select
                        id="status"
                        name="status"
                        defaultValue={task?.status ?? 'todo'}
                        className={selectClassName}
                    >
                        {statuses.map((status) => (
                            <option key={status.value} value={status.value}>
                                {status.label}
                            </option>
                        ))}
                    </select>
                    <InputError message={errors.status} />
                </div>

                <div className="grid gap-2">
                    <Label htmlFor="priority">Priority</Label>
                    <select
                        id="priority"
                        name="priority"
                        defaultValue={task?.priority ?? 2}
                        className={selectClassName}
                    >
                        {priorities.map((priority) => (
                            <option key={priority.value} value={priority.value}>
                                {priority.label}
                            </option>
                        ))}
                    </select>
                    <InputError message={errors.priority} />
                </div>

                <div className="grid gap-2">
                    <Label htmlFor="due_at">Due date</Label>
                    <Input
                        id="due_at"
                        name="due_at"
                        type="date"
                        defaultValue={dueDate(task?.due_at ?? null)}
                    />
                    <InputError message={errors.due_at} />
                </div>

                <div className="grid gap-2">
                    <Label htmlFor="assignee_id">Assignee</Label>
                    <select
                        id="assignee_id"
                        name="assignee_id"
                        defaultValue={task?.assignee_id ?? ''}
                        className={selectClassName}
                    >
                        <option value="">Unassigned</option>
                        {members.map((member) => (
                            <option key={member.id} value={member.id}>
                                {member.name}
                            </option>
                        ))}
                    </select>
                    <InputError message={errors.assignee_id} />
                </div>
            </div>
        </>
    );
}
