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
