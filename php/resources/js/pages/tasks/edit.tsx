import { Form, Head, Link } from '@inertiajs/react';
import TaskController from '@/actions/App/Http/Controllers/TaskController';
import Heading from '@/components/heading';
import TaskFields from '@/components/task-fields';
import { Button } from '@/components/ui/button';
import { index as projectsIndex } from '@/routes/projects';
import { show } from '@/routes/projects/tasks';
import type { Project, ProjectMember, Task } from '@/types';

type Props = {
    project: Project;
    task: Task;
    members: ProjectMember[];
};

export default function TaskEdit({ project, task, members }: Props) {
    return (
        <>
            <Head title={`Edit ${task.title}`} />
            <div className="flex max-w-xl flex-col gap-4 p-4">
                <Heading title="Edit task" description={project.name} />
                <Form
                    {...TaskController.update.form({ project, task })}
                    className="space-y-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <TaskFields
                                task={task}
                                members={members}
                                errors={errors}
                            />
                            <div className="flex items-center gap-4">
                                <Button disabled={processing}>Save</Button>
                                <Button variant="ghost" asChild>
                                    <Link href={show({ project, task })}>
                                        Cancel
                                    </Link>
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}

TaskEdit.layout = {
    breadcrumbs: [{ title: 'Projects', href: projectsIndex() }],
};
