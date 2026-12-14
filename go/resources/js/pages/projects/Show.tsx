import { Form, Link } from '@inertiajs/react';

import TextField from '../../components/TextField';
import AppLayout from '../../layouts/AppLayout';
import type { Project, ProjectMember } from '../../types/global';

interface Props {
    project: Project;
    members: ProjectMember[];
    can: { update: boolean; delete: boolean; manageMembers: boolean };
}

export default function Show({ project, members, can }: Props) {
    return (
        <AppLayout title={project.name}>
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="grid gap-1">
                    <h1 className="text-lg font-semibold text-gray-900">{project.name}</h1>
                    {project.description && <p className="text-sm whitespace-pre-line">{project.description}</p>}
                </div>
                <div className="flex items-center gap-3">
                    <Link
                        href={`/projects/${project.id}/tasks`}
                        className="rounded-md bg-gray-900 px-3 py-1.5 text-sm text-white"
                    >
                        Tasks
                    </Link>
                    {can.update && (
                        <Link
                            href={`/projects/${project.id}/edit`}
                            className="rounded-md border border-gray-300 px-3 py-1.5 text-sm hover:bg-gray-50"
                        >
                            Edit
                        </Link>
                    )}
                    {can.delete && (
                        <Link
                            href={`/projects/${project.id}`}
                            method="delete"
                            as="button"
                            onBefore={() => confirm(`Delete ${project.name}? Its tasks are deleted too.`)}
                            className="rounded-md border border-red-300 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
                        >
                            Delete
                        </Link>
                    )}
                </div>
            </div>

            <section className="grid gap-3">
                <h2 className="font-semibold text-gray-900">Members</h2>
                <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                    {members.map((member) => (
                        <li key={member.id} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div className="grid min-w-0">
                                <span className="truncate font-medium text-gray-900">{member.name}</span>
                                <span className="truncate text-sm">{member.email}</span>
                            </div>
                            <div className="flex shrink-0 items-center gap-3 text-sm">
                                <span>{member.join.role}</span>
                                {can.manageMembers && member.join.role !== 'owner' && (
                                    <Link
                                        href={`/projects/${project.id}/members/${member.id}`}
                                        method="delete"
                                        as="button"
                                        preserveScroll
                                        onBefore={() => confirm(`Remove ${member.name} from this project?`)}
                                        className="text-red-700 underline underline-offset-4"
                                    >
                                        Remove
                                    </Link>
                                )}
                            </div>
                        </li>
                    ))}
                </ul>
                {can.manageMembers && (
                    <Form
                        action={`/projects/${project.id}/members`}
                        method="post"
                        resetOnSuccess
                        options={{ preserveScroll: true }}
                        className="flex flex-wrap items-start gap-3"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="min-w-0 grow">
                                    <TextField
                                        label="Add a member by email"
                                        name="email"
                                        type="email"
                                        required
                                        error={errors.email}
                                    />
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="mt-6 rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                                >
                                    Add
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </section>
        </AppLayout>
    );
}
