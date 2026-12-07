import { Head, router, useForm } from '@inertiajs/react';
import { AppShell } from '../../components/AppShell';
import type { PageSummary, WorkspaceMember, WorkspaceSummary } from '../../types';

interface WorkspaceSettingsProps {
    workspaces: WorkspaceSummary[];
    workspace: WorkspaceSummary;
    pages: PageSummary[];
    members: WorkspaceMember[];
}

export default function WorkspaceSettings({
    workspaces,
    workspace,
    pages,
    members,
}: WorkspaceSettingsProps) {
    const isOwner = workspace.role === 'owner';

    const wsForm = useForm({
        name: workspace.name,
        icon: workspace.icon,
    });

    const inviteForm = useForm({
        email: '',
        role: 'editor' as 'owner' | 'editor' | 'viewer',
    });

    return (
        <AppShell workspaces={workspaces} workspace={workspace} pages={pages}>
            <Head title={`Workspace Settings — ${workspace.name}`} />
            <div className="mx-auto max-w-3xl px-4 py-6 pt-14 sm:px-8 md:py-10">
                <h1 className="text-xl font-bold tracking-tight sm:text-2xl">Workspace Settings</h1>
                <p className="mt-1 text-sm text-neutral-500">
                    Manage workspace branding and multi-user access roles.
                </p>

                {/* General */}
                <section className="mt-6 rounded-xl border border-neutral-200 p-4 sm:mt-8 sm:p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">General</h2>
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            wsForm.patch(`/workspaces/${workspace.id}`);
                        }}
                        className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-end sm:gap-4"
                    >
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">Icon</label>
                            <input
                                type="text"
                                disabled={!isOwner}
                                value={wsForm.data.icon}
                                onChange={(e) => wsForm.setData('icon', e.target.value)}
                                className="mt-1 w-16 rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-center text-base disabled:opacity-50 dark:border-neutral-700"
                            />
                        </div>
                        <div className="min-w-0 flex-1">
                            <label className="block text-xs font-medium text-neutral-500">
                                Workspace name
                            </label>
                            <input
                                type="text"
                                required
                                disabled={!isOwner}
                                value={wsForm.data.name}
                                onChange={(e) => wsForm.setData('name', e.target.value)}
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-base disabled:opacity-50 sm:text-sm dark:border-neutral-700"
                            />
                            {wsForm.errors.name && (
                                <p className="mt-1 text-xs text-red-600">{wsForm.errors.name}</p>
                            )}
                        </div>
                        {isOwner && (
                            <button
                                type="submit"
                                disabled={wsForm.processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50 sm:w-auto sm:py-2"
                            >
                                Save
                            </button>
                        )}
                    </form>
                </section>

                {/* Invite Member */}
                {isOwner && (
                    <section className="mt-6 rounded-xl border border-neutral-200 p-4 sm:p-6 dark:border-neutral-800">
                        <h2 className="text-base font-semibold">Add member</h2>
                        <p className="mt-1 text-xs text-neutral-500">
                            Invite an existing registered user by their email address.
                        </p>
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                inviteForm.post(`/workspaces/${workspace.id}/members`, {
                                    onSuccess: () => inviteForm.reset('email'),
                                });
                            }}
                            className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-start"
                        >
                            <div className="min-w-0 flex-1">
                                <input
                                    type="email"
                                    required
                                    value={inviteForm.data.email}
                                    onChange={(e) => inviteForm.setData('email', e.target.value)}
                                    placeholder="teammate@example.com"
                                    className="w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-base sm:text-sm dark:border-neutral-700"
                                />
                                {inviteForm.errors.email && (
                                    <p className="mt-1 text-xs text-red-600">{inviteForm.errors.email}</p>
                                )}
                            </div>
                            <select
                                value={inviteForm.data.role}
                                onChange={(e) =>
                                    inviteForm.setData('role', e.target.value as 'owner' | 'editor' | 'viewer')
                                }
                                className="rounded-lg border border-neutral-300 bg-white px-3 py-2.5 text-sm sm:py-2 dark:border-neutral-700 dark:bg-neutral-900"
                            >
                                <option value="editor">Editor</option>
                                <option value="viewer">Viewer</option>
                                <option value="owner">Owner</option>
                            </select>
                            <button
                                type="submit"
                                disabled={inviteForm.processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50 sm:w-auto sm:py-2"
                            >
                                Add member
                            </button>
                        </form>
                    </section>
                )}

                {/* Members List */}
                <section className="mt-6 rounded-xl border border-neutral-200 p-4 sm:p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">Members ({members.length})</h2>
                    <div className="mt-4 divide-y divide-neutral-200 dark:divide-neutral-800">
                        {members.map((m) => (
                            <div
                                key={m.id}
                                className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
                            >
                                <div className="min-w-0">
                                    <div className="truncate text-sm font-medium">{m.name}</div>
                                    <div className="truncate text-xs text-neutral-500">{m.email}</div>
                                </div>
                                <div className="flex items-center gap-2">
                                    {isOwner ? (
                                        <>
                                            <select
                                                value={m.role}
                                                onChange={(e) =>
                                                    router.patch(`/workspaces/${workspace.id}/members/${m.id}`, {
                                                        role: e.target.value,
                                                    })
                                                }
                                                className="rounded-md border border-neutral-300 bg-white px-2 py-1 text-xs dark:border-neutral-700 dark:bg-neutral-900"
                                            >
                                                <option value="owner">Owner</option>
                                                <option value="editor">Editor</option>
                                                <option value="viewer">Viewer</option>
                                            </select>
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    router.delete(`/workspaces/${workspace.id}/members/${m.id}`)
                                                }
                                                className="rounded-md px-2 py-1 text-xs text-red-600 hover:bg-red-50 dark:hover:bg-red-950"
                                            >
                                                Remove
                                            </button>
                                        </>
                                    ) : (
                                        <span className="rounded-full bg-neutral-100 px-2.5 py-0.5 text-xs capitalize text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
                                            {m.role}
                                        </span>
                                    )}
                                </div>
                            </div>
                        ))}
                    </div>
                </section>
            </div>
        </AppShell>
    );
}
