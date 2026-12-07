import { Head, Link, useForm } from '@inertiajs/react';

export default function Register() {
    const form = useForm({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.post('/register');
    };

    return (
        <>
            <Head title="Create account — Notecraft" />
            <div className="flex min-h-dvh items-center justify-center bg-neutral-50 px-4 py-8 dark:bg-[#191919]">
                <div className="w-full max-w-sm rounded-2xl border border-neutral-200 bg-white p-6 shadow-sm sm:p-8 dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="mb-6 text-center">
                        <div className="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-xl bg-indigo-600 text-xl text-white shadow-xs">
                            ✨
                        </div>
                        <h1 className="text-xl font-semibold tracking-tight">Create your account</h1>
                        <p className="mt-1 text-xs text-neutral-500">
                            Start organizing notes and connect AI agents via MCP
                        </p>
                    </div>

                    <form onSubmit={submit} className="flex flex-col gap-3.5">
                        <div>
                            <label className="block text-xs font-medium text-neutral-700 dark:text-neutral-300">
                                Full name
                            </label>
                            <input
                                type="text"
                                required
                                autoFocus
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                placeholder="Ada Lovelace"
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm outline-none focus:border-indigo-500 dark:border-neutral-700"
                            />
                            {form.errors.name && (
                                <p className="mt-1 text-xs text-red-600">{form.errors.name}</p>
                            )}
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-neutral-700 dark:text-neutral-300">
                                Email
                            </label>
                            <input
                                type="email"
                                required
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                placeholder="ada@example.com"
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm outline-none focus:border-indigo-500 dark:border-neutral-700"
                            />
                            {form.errors.email && (
                                <p className="mt-1 text-xs text-red-600">{form.errors.email}</p>
                            )}
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-neutral-700 dark:text-neutral-300">
                                Password
                            </label>
                            <input
                                type="password"
                                required
                                minLength={8}
                                value={form.data.password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                placeholder="At least 8 characters"
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm outline-none focus:border-indigo-500 dark:border-neutral-700"
                            />
                            {form.errors.password && (
                                <p className="mt-1 text-xs text-red-600">{form.errors.password}</p>
                            )}
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-neutral-700 dark:text-neutral-300">
                                Confirm password
                            </label>
                            <input
                                type="password"
                                required
                                minLength={8}
                                value={form.data.password_confirmation}
                                onChange={(e) => form.setData('password_confirmation', e.target.value)}
                                placeholder="Repeat password"
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm outline-none focus:border-indigo-500 dark:border-neutral-700"
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="mt-2 w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-indigo-700 disabled:opacity-50"
                        >
                            {form.processing ? 'Creating account...' : 'Create account'}
                        </button>
                    </form>

                    <p className="mt-6 text-center text-xs text-neutral-500">
                        Already have an account?{' '}
                        <Link href="/login" className="font-medium text-indigo-600 hover:underline">
                            Sign in
                        </Link>
                    </p>
                </div>
            </div>
        </>
    );
}
