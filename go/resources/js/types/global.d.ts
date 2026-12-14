export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface Project {
    id: number;
    name: string;
    description: string | null;
    owner_id: number;
    created_at: string;
    updated_at: string;
    members_count?: number;
}

export interface ProjectMember extends User {
    join: { role: 'owner' | 'member'; created_at: string; updated_at: string };
}

export type TaskStatus = 'todo' | 'doing' | 'done';

export type TaskPriority = 1 | 2 | 3;

export interface Task {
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
}

export interface Tag {
    id: number;
    project_id: number;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface Comment {
    id: number;
    task_id: number;
    user_id: number;
    body: string;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface Attachment {
    id: number;
    task_id: number;
    user_id: number | null;
    name: string;
    mime_type: string;
    size: number;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    links: PaginationLink[];
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: User | null };
        };
        flashDataType: {
            status?: string;
        };
    }
}
