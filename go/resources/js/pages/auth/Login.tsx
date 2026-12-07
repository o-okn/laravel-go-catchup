import { Form, Link } from '@inertiajs/react';

import InputError from '../../components/InputError';
import TextField from '../../components/TextField';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout title="Log in" description="Enter your email and password to log in.">
            <Form action="/login" method="post" resetOnSuccess={['password']} className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            required
                            autoFocus
                            autoComplete="email"
                            error={errors.email}
                        />
                        <TextField
                            label="Password"
                            name="password"
                            type="password"
                            required
                            autoComplete="current-password"
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>
                        <InputError message={errors.remember} />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                        >
                            Log in
                        </button>
                    </>
                )}
            </Form>
            <p className="text-center text-sm">
                Don't have an account?{' '}
                <Link href="/register" className="underline underline-offset-4">
                    Sign up
                </Link>
            </p>
        </AuthLayout>
    );
}
