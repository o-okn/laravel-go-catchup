import type { Project } from '../types/global';
import InputError from './InputError';
import TextField from './TextField';

interface Props {
    project?: Project;
    errors: Partial<Record<'name' | 'description', string>>;
}

export default function ProjectFields({ project, errors }: Props) {
    return (
        <>
            <TextField label="Name" name="name" required defaultValue={project?.name} error={errors.name} />
            <div className="grid gap-1.5">
                <label htmlFor="description" className="text-sm font-medium text-gray-900">
                    Description
                </label>
                <textarea
                    id="description"
                    name="description"
                    rows={4}
                    defaultValue={project?.description ?? ''}
                    className="rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                />
                <InputError message={errors.description} />
            </div>
        </>
    );
}
