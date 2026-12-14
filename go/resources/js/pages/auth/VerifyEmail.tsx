import { Form, Link } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    return (
        <AuthLayout
            title="Verify your email"
            description={`We've sent a verification link to ${email}. Open it to continue.`}
        >
            <Form action="/email/verification-notification" method="post" className="grid gap-4">
                {({ processing }) => (
                    <button
                        type="submit"
                        disabled={processing}
                        className="rounded-md bg-gray-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                    >
                        Resend verification email
                    </button>
                )}
            </Form>
            <Link href="/logout" method="post" as="button" className="text-sm underline underline-offset-4">
                Log out
            </Link>
        </AuthLayout>
    );
}
