import { Form, Head, Link } from '@inertiajs/react';
import ProjectController from '@/actions/App/Http/Controllers/ProjectController';
import ProjectMemberController from '@/actions/App/Http/Controllers/ProjectMemberController';
import Heading from '@/components/heading';
import InputError from '@/components/input-error';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { edit, index } from '@/routes/projects';
import { index as tasksIndex } from '@/routes/projects/tasks';
import type { Project, ProjectMember } from '@/types';

type Props = {
    project: Project;
    members: ProjectMember[];
    can: { update: boolean; delete: boolean; manageMembers: boolean };
};

export default function ProjectShow({ project, members, can }: Props) {
    return (
        <>
            <Head title={project.name} />
            <div className="flex flex-col gap-6 p-4">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="space-y-1">
                        <h1 className="text-xl font-semibold tracking-tight">
                            {project.name}
                        </h1>
                        {project.description && (
                            <p className="text-sm whitespace-pre-line text-muted-foreground">
                                {project.description}
                            </p>
                        )}
                    </div>
                    <div className="flex items-center gap-2">
                        <Button asChild>
                            <Link href={tasksIndex(project)}>Tasks</Link>
                        </Button>
                        {can.update && (
                            <Button variant="outline" asChild>
                                <Link href={edit(project)}>Edit</Link>
                            </Button>
                        )}
                        {can.delete && (
                            <Form
                                {...ProjectController.destroy.form(project)}
                                onBefore={() =>
                                    confirm(
                                        `Delete ${project.name}? Its tasks are deleted too.`,
                                    )
                                }
                            >
                                {({ processing }) => (
                                    <Button
                                        variant="destructive"
                                        disabled={processing}
                                    >
                                        Delete
                                    </Button>
                                )}
                            </Form>
                        )}
                    </div>
                </div>

                <section className="flex max-w-2xl flex-col gap-4">
                    <Heading variant="small" title="Members" />
                    <ul className="divide-y rounded-xl border">
                        {members.map((member) => (
                            <li
                                key={member.id}
                                className="flex items-center justify-between gap-4 px-4 py-3"
                            >
                                <div className="grid min-w-0">
                                    <span className="truncate font-medium">
                                        {member.name}
                                    </span>
                                    <span className="truncate text-sm text-muted-foreground">
                                        {member.email}
                                    </span>
                                </div>
                                <div className="flex shrink-0 items-center gap-2">
                                    <Badge
                                        variant={
                                            member.membership.role === 'owner'
                                                ? 'default'
                                                : 'secondary'
                                        }
                                    >
                                        {member.membership.role}
                                    </Badge>
                                    {can.manageMembers &&
                                        member.membership.role !== 'owner' && (
                                            <Form
                                                {...ProjectMemberController.destroy.form(
                                                    { project, member },
                                                )}
                                                options={{
                                                    preserveScroll: true,
                                                }}
                                                onBefore={() =>
                                                    confirm(
                                                        `Remove ${member.name} from this project?`,
                                                    )
                                                }
                                            >
                                                {({ processing }) => (
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        disabled={processing}
                                                    >
                                                        Remove
                                                    </Button>
                                                )}
                                            </Form>
                                        )}
                                </div>
                            </li>
                        ))}
                    </ul>

                    {can.manageMembers && (
                        <Form
                            {...ProjectMemberController.store.form(project)}
                            options={{ preserveScroll: true }}
                            resetOnSuccess
                            className="grid gap-2"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <Label htmlFor="email">
                                        Add a member by email
                                    </Label>
                                    <div className="flex gap-2">
                                        <Input
                                            id="email"
                                            name="email"
                                            type="email"
                                            required
                                            placeholder="email@example.com"
                                        />
                                        <Button disabled={processing}>
                                            Add
                                        </Button>
                                    </div>
                                    <InputError message={errors.email} />
                                </>
                            )}
                        </Form>
                    )}
                </section>
            </div>
        </>
    );
}

ProjectShow.layout = {
    breadcrumbs: [{ title: 'Projects', href: index() }],
};
