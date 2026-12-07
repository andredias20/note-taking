import { Head, useForm, usePage } from '@inertiajs/react';
import { AppShell } from '../../components/AppShell';
import type { PageSummary, SharedProps, WorkspaceSummary } from '../../types';

interface AccountSettingsProps {
    workspaces: WorkspaceSummary[];
    workspace: WorkspaceSummary | null;
    pages: PageSummary[];
}

export default function AccountSettings({ workspaces, workspace, pages }: AccountSettingsProps) {
    const user = usePage<SharedProps>().props.auth.user;

    const profileForm = useForm({
        name: user?.name ?? '',
        email: user?.email ?? '',
    });

    const passwordForm = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    return (
        <AppShell workspaces={workspaces} workspace={workspace} pages={pages}>
            <Head title="Account & Security — Notecraft" />
            <div className="mx-auto max-w-2xl px-4 py-6 pt-14 sm:px-8 md:py-10">
                <h1 className="text-xl font-bold tracking-tight sm:text-2xl">Account & Security</h1>
                <p className="mt-1 text-sm text-neutral-500">
                    Update your profile details and keep your account secure.
                </p>

                {/* Profile */}
                <section className="mt-6 rounded-xl border border-neutral-200 p-4 sm:mt-8 sm:p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">Profile</h2>
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            profileForm.patch('/settings/account/profile');
                        }}
                        className="mt-4 flex flex-col gap-4"
                    >
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">Name</label>
                            <input
                                type="text"
                                required
                                value={profileForm.data.name}
                                onChange={(e) => profileForm.setData('name', e.target.value)}
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                            />
                            {profileForm.errors.name && (
                                <p className="mt-1 text-xs text-red-600">{profileForm.errors.name}</p>
                            )}
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">Email</label>
                            <input
                                type="email"
                                required
                                value={profileForm.data.email}
                                onChange={(e) => profileForm.setData('email', e.target.value)}
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                            />
                            {profileForm.errors.email && (
                                <p className="mt-1 text-xs text-red-600">{profileForm.errors.email}</p>
                            )}
                        </div>
                        <div>
                            <button
                                type="submit"
                                disabled={profileForm.processing}
                                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
                            >
                                Save profile
                            </button>
                        </div>
                    </form>
                </section>

                {/* Password */}
                <section className="mt-6 rounded-xl border border-neutral-200 p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">Change Password</h2>
                    <p className="mt-1 text-xs text-neutral-500">
                        Updating your password automatically signs out other devices.
                    </p>
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            passwordForm.patch('/settings/account/password', {
                                onSuccess: () => passwordForm.reset(),
                            });
                        }}
                        className="mt-4 flex flex-col gap-4"
                    >
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">
                                Current password
                            </label>
                            <input
                                type="password"
                                required
                                value={passwordForm.data.current_password}
                                onChange={(e) => passwordForm.setData('current_password', e.target.value)}
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                            />
                            {passwordForm.errors.current_password && (
                                <p className="mt-1 text-xs text-red-600">
                                    {passwordForm.errors.current_password}
                                </p>
                            )}
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">New password</label>
                            <input
                                type="password"
                                required
                                minLength={8}
                                value={passwordForm.data.password}
                                onChange={(e) => passwordForm.setData('password', e.target.value)}
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                            />
                            {passwordForm.errors.password && (
                                <p className="mt-1 text-xs text-red-600">{passwordForm.errors.password}</p>
                            )}
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-neutral-500">
                                Confirm new password
                            </label>
                            <input
                                type="password"
                                required
                                minLength={8}
                                value={passwordForm.data.password_confirmation}
                                onChange={(e) =>
                                    passwordForm.setData('password_confirmation', e.target.value)
                                }
                                className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                            />
                        </div>
                        <div>
                            <button
                                type="submit"
                                disabled={passwordForm.processing}
                                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
                            >
                                Update password
                            </button>
                        </div>
                    </form>
                </section>
            </div>
        </AppShell>
    );
}
