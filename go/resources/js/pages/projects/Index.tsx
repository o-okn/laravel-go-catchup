import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Project } from '../../types/global';

export default function Index({ projects }: { projects: Project[] }) {
    return (
        <AppLayout title="Projects">
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-lg font-semibold text-gray-900">Projects</h1>
                <Link href="/projects/create" className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white">
                    New project
                </Link>
            </div>
            {projects.length === 0 ? (
                <p className="text-sm">You don't belong to any projects yet.</p>
            ) : (
                <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                    {projects.map((project) => (
                        <li key={project.id}>
                            <Link href={`/projects/${project.id}`} className="grid gap-1 px-4 py-3 hover:bg-gray-50">
                                <span className="font-medium text-gray-900">{project.name}</span>
                                <span className="text-sm">
                                    {project.members_count} {project.members_count === 1 ? 'member' : 'members'}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
