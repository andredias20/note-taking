import { Head, Link } from '@inertiajs/react';

interface ErrorProps {
    status: number;
    message?: string;
}

const TITLES: Record<number, string> = {
    403: 'Access Denied',
    404: 'Page Not Found',
    500: 'Server Error',
    503: 'Service Unavailable',
};

export default function Error({ status, message }: ErrorProps) {
    const title = TITLES[status] || 'Something went wrong';
    return (
        <>
            <Head title={`${status} — ${title}`} />
            <div className="flex min-h-screen flex-col items-center justify-center px-6 text-center">
                <span className="rounded-full bg-indigo-50 px-3 py-1 font-mono text-xs font-semibold text-indigo-600 dark:bg-indigo-950/60 dark:text-indigo-300">
                    {status}
                </span>
                <h1 className="mt-4 text-3xl font-bold tracking-tight">{title}</h1>
                <p className="mt-2 max-w-md text-sm text-neutral-500">
                    {message || 'The page you requested could not be loaded.'}
                </p>
                <Link
                    href="/"
                    className="mt-6 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
                >
                    Back to workspace
                </Link>
            </div>
        </>
    );
}
