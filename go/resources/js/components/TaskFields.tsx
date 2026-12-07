import type { ProjectMember, Task } from '../types/global';
import InputError from './InputError';
import { dueDate, priorities, statuses } from './TaskLabels';
import TextField from './TextField';

type Field = 'title' | 'body' | 'status' | 'priority' | 'due_at' | 'assignee_id';

interface Props {
    task?: Task;
    members: ProjectMember[];
    errors: Partial<Record<Field, string>>;
}

const control = 'rounded-md border border-gray-300 bg-white px-3 py-2 text-sm focus:border-gray-900 focus:outline-none';

export default function TaskFields({ task, members, errors }: Props) {
    return (
        <>
            <TextField label="Title" name="title" required defaultValue={task?.title} error={errors.title} />
            <div className="grid gap-1.5">
                <label htmlFor="body" className="text-sm font-medium text-gray-900">
                    Description
                </label>
                <textarea id="body" name="body" rows={4} defaultValue={task?.body ?? ''} className={control} />
                <InputError message={errors.body} />
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid gap-1.5">
                    <label htmlFor="status" className="text-sm font-medium text-gray-900">
                        Status
                    </label>
                    <select id="status" name="status" defaultValue={task?.status ?? 'todo'} className={control}>
                        {statuses.map((status) => (
                            <option key={status.value} value={status.value}>
                                {status.label}
                            </option>
                        ))}
                    </select>
                    <InputError message={errors.status} />
                </div>
                <div className="grid gap-1.5">
                    <label htmlFor="priority" className="text-sm font-medium text-gray-900">
                        Priority
                    </label>
                    <select id="priority" name="priority" defaultValue={task?.priority ?? 2} className={control}>
                        {priorities.map((priority) => (
                            <option key={priority.value} value={priority.value}>
                                {priority.label}
                            </option>
                        ))}
                    </select>
                    <InputError message={errors.priority} />
                </div>
                <TextField
                    label="Due date"
                    name="due_at"
                    type="date"
                    defaultValue={dueDate(task?.due_at ?? null)}
                    error={errors.due_at}
                />
                <div className="grid gap-1.5">
                    <label htmlFor="assignee_id" className="text-sm font-medium text-gray-900">
                        Assignee
                    </label>
                    <select
                        id="assignee_id"
                        name="assignee_id"
                        defaultValue={task?.assignee_id ?? ''}
                        className={control}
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
