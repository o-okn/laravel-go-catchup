import { Form, Head, Link } from '@inertiajs/react';
import TaskController from '@/actions/App/Http/Controllers/TaskController';
import Heading from '@/components/heading';
import TaskFields from '@/components/task-fields';
import { Button } from '@/components/ui/button';
import { index as projectsIndex } from '@/routes/projects';
import { index } from '@/routes/projects/tasks';
import type { Project, ProjectMember } from '@/types';

type Props = {
    project: Project;
    members: ProjectMember[];
};

export default function TaskCreate({ project, members }: Props) {
    return (
        <>
            <Head title={`New task in ${project.name}`} />
            <div className="flex max-w-xl flex-col gap-4 p-4">
                <Heading title="New task" description={project.name} />
                <Form
                    {...TaskController.store.form(project)}
                    className="space-y-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <TaskFields members={members} errors={errors} />
                            <div className="flex items-center gap-4">
                                <Button disabled={processing}>
                                    Create task
                                </Button>
                                <Button variant="ghost" asChild>
                                    <Link href={index(project)}>Cancel</Link>
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}

TaskCreate.layout = {
    breadcrumbs: [{ title: 'Projects', href: projectsIndex() }],
};
