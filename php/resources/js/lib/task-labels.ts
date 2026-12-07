import type { TaskPriority, TaskStatus } from '@/types';

export const statuses: { value: TaskStatus; label: string }[] = [
    { value: 'todo', label: 'To do' },
    { value: 'doing', label: 'Doing' },
    { value: 'done', label: 'Done' },
];

export const priorities: { value: TaskPriority; label: string }[] = [
    { value: 3, label: 'High' },
    { value: 2, label: 'Medium' },
    { value: 1, label: 'Low' },
];

export function statusLabel(status: TaskStatus): string {
    return statuses.find((s) => s.value === status)?.label ?? status;
}

export function priorityLabel(priority: TaskPriority): string {
    return (
        priorities.find((p) => p.value === priority)?.label ?? String(priority)
    );
}

// Due dates are stored as the last second of the day in UTC, so the date part is the day itself.
export function dueDate(dueAt: string | null): string {
    return dueAt ? dueAt.slice(0, 10) : '';
}
