import type { User } from '@/types/auth';

export type ProjectRole = 'owner' | 'member';

export type Project = {
    id: number;
    name: string;
    description: string | null;
    owner_id: number;
    created_at: string;
    updated_at: string;
    members_count?: number;
};

export type ProjectMember = User & {
    membership: {
        role: ProjectRole;
        created_at: string;
        updated_at: string;
    };
};
