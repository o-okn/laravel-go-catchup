import { Form, Link } from '@inertiajs/react';

import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout title="Create an account" description="Enter your details below to create your account.">
            <Form
                action="/register"
                method="post"
                resetOnSuccess={['password', 'password_confirmation']}
                className="grid gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Name"
                            name="name"
                            required
                            autoFocus
                            autoComplete="name"
                            error={errors.name}
                        />
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            required
                            autoComplete="email"
                            error={errors.email}
                        />
                        <TextField
                            label="Password"
                            name="password"
                            type="password"
                            required
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <TextField
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            required
                            autoComplete="new-password"
                            error={errors.password_confirmation}
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                        >
                            Create account
                        </button>
                    </>
                )}
            </Form>
            <p className="text-center text-sm">
                Already have an account?{' '}
                <Link href="/login" className="underline underline-offset-4">
                    Log in
                </Link>
            </p>
        </AuthLayout>
    );
}
