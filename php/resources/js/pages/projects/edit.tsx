import { Form, Head, Link } from '@inertiajs/react';
import ProjectController from '@/actions/App/Http/Controllers/ProjectController';
import Heading from '@/components/heading';
import ProjectFields from '@/components/project-fields';
import { Button } from '@/components/ui/button';
import { index, show } from '@/routes/projects';
import type { Project } from '@/types';

export default function ProjectEdit({ project }: { project: Project }) {
    return (
        <>
            <Head title={`Edit ${project.name}`} />
            <div className="flex max-w-xl flex-col gap-4 p-4">
                <Heading title="Edit project" />
                <Form
                    {...ProjectController.update.form(project)}
                    className="space-y-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <ProjectFields project={project} errors={errors} />
                            <div className="flex items-center gap-4">
                                <Button disabled={processing}>Save</Button>
                                <Button variant="ghost" asChild>
                                    <Link href={show(project)}>Cancel</Link>
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}

ProjectEdit.layout = {
    breadcrumbs: [{ title: 'Projects', href: index() }],
};
