import type { User } from '@/types/auth';

export type TaskStatus = 'todo' | 'doing' | 'done';

export type TaskPriority = 1 | 2 | 3;

export type Task = {
    id: number;
    project_id: number;
    title: string;
    body: string | null;
    status: TaskStatus;
    priority: TaskPriority;
    due_at: string | null;
    assignee_id: number | null;
    creator_id: number;
    completed_at: string | null;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
    assignee?: User | null;
    creator?: User | null;
    tags?: Tag[];
    comments?: Comment[];
    attachments?: Attachment[];
    comments_count?: number;
};

export type Tag = {
    id: number;
    project_id: number;
    name: string;
    created_at: string;
    updated_at: string;
};

export type Comment = {
    id: number;
    task_id: number;
    user_id: number;
    body: string;
    created_at: string;
    updated_at: string;
    user?: User | null;
};

export type Attachment = {
    id: number;
    task_id: number;
    user_id: number | null;
    name: string;
    mime_type: string;
    size: number;
    created_at: string;
    updated_at: string;
    user?: User | null;
};

export type PaginationLink = {
    url: string | null;
    label: string;
    page: number | null;
    active: boolean;
};

export type Paginator<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    links: PaginationLink[];
};
