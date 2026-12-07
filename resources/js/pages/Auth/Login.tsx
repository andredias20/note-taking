import { Head, Link, useForm } from '@inertiajs/react';

export default function Login() {
    const form = useForm({
        email: '',
        password: '',
        remember: false,
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.post('/login');
    };

    return (
        <>
            <Head title="Sign in — Notecraft" />
            <div className="flex min-h-dvh items-center justify-center bg-neutral-50 px-4 py-8 dark:bg-[#191919]">
                <div className="w-full max-w-sm rounded-2xl border border-neutral-200 bg-white p-6 shadow-sm sm:p-8 dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="mb-6 text-center">
                        <div className="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-xl bg-indigo-600 text-xl text-white shadow-xs">
                            📝
                        </div>
                        <h1 className="text-xl font-semibold tracking-tight">Sign in to Notecraft</h1>
                        <p className="mt-1 text-xs text-neutral-500">
                            Notion-style workspace with built-in MCP server
                        </p>
                    </div>

                    <form onSubmit={submit} className="flex flex-col gap-4">
                        <div>
                            <label className="block text-xs font-medium text-neutral-700 dark:text-neutral-300">
                                Email
                            </label>
                            <input
                                type="email"
                                required
                                autoFocus
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                placeholder="you@example.com"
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
                                value={form.data.password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                placeholder="••••••••"
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm outline-none focus:border-indigo-500 dark:border-neutral-700"
                            />
                            {form.errors.password && (
                                <p className="mt-1 text-xs text-red-600">{form.errors.password}</p>
                            )}
                        </div>

                        <label className="flex items-center gap-2 text-xs text-neutral-600 dark:text-neutral-400">
                            <input
                                type="checkbox"
                                checked={form.data.remember}
                                onChange={(e) => form.setData('remember', e.target.checked)}
                                className="rounded border-neutral-300 text-indigo-600"
                            />
                            Remember me
                        </label>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="mt-1 w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-indigo-700 disabled:opacity-50"
                        >
                            {form.processing ? 'Signing in...' : 'Sign in'}
                        </button>
                    </form>

                    <p className="mt-6 text-center text-xs text-neutral-500">
                        Don&apos;t have an account?{' '}
                        <Link href="/register" className="font-medium text-indigo-600 hover:underline">
                            Create one
                        </Link>
                    </p>
                </div>
            </div>
        </>
    );
}
