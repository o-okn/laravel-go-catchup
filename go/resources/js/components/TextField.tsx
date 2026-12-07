import type { InputHTMLAttributes } from 'react';

import InputError from './InputError';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    name: string;
    error?: string;
}

export default function TextField({ label, name, error, ...input }: Props) {
    return (
        <div className="grid gap-1.5">
            <label htmlFor={name} className="text-sm font-medium text-gray-900">
                {label}
            </label>
            <input
                id={name}
                name={name}
                className="rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                {...input}
            />
            <InputError message={error} />
        </div>
    );
}
