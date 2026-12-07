import { Head, Link } from '@inertiajs/react';
import Heading from '@/components/heading';
import { Button } from '@/components/ui/button';
import { create, index, show } from '@/routes/projects';
import type { Project } from '@/types';

export default function ProjectIndex({ projects }: { projects: Project[] }) {
    return (
        <>
            <Head title="Projects" />
            <div className="flex flex-col gap-4 p-4">
                <div className="flex items-start justify-between gap-4">
                    <Heading
                        title="Projects"
                        description="Projects you own or belong to"
                    />
                    <Button asChild>
                        <Link href={create()}>New project</Link>
                    </Button>
                </div>

                {projects.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                        You don't belong to any projects yet.
                    </p>
                ) : (
                    <ul className="divide-y rounded-xl border">
                        {projects.map((project) => (
                            <li key={project.id}>
                                <Link
                                    href={show(project)}
                                    className="grid gap-1 px-4 py-3 hover:bg-accent"
                                >
                                    <span className="font-medium">
                                        {project.name}
                                    </span>
                                    <span className="text-sm text-muted-foreground">
                                        {project.members_count}{' '}
                                        {project.members_count === 1
                                            ? 'member'
                                            : 'members'}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </>
    );
}

ProjectIndex.layout = {
    breadcrumbs: [{ title: 'Projects', href: index() }],
};
