import { Form, Head, Link } from '@inertiajs/react';
import ProjectController from '@/actions/App/Http/Controllers/ProjectController';
import Heading from '@/components/heading';
import ProjectFields from '@/components/project-fields';
import { Button } from '@/components/ui/button';
import { create, index } from '@/routes/projects';

export default function ProjectCreate() {
    return (
        <>
            <Head title="New project" />
            <div className="flex max-w-xl flex-col gap-4 p-4">
                <Heading title="New project" />
                <Form {...ProjectController.store.form()} className="space-y-6">
                    {({ errors, processing }) => (
                        <>
                            <ProjectFields errors={errors} />
                            <div className="flex items-center gap-4">
                                <Button disabled={processing}>
                                    Create project
                                </Button>
                                <Button variant="ghost" asChild>
                                    <Link href={index()}>Cancel</Link>
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}

ProjectCreate.layout = {
    breadcrumbs: [
        { title: 'Projects', href: index() },
        { title: 'New project', href: create() },
    ],
};
