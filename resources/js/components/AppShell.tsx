import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import { appFetch } from '../lib/csrf';
import type { PageSummary, SharedProps, WorkspaceSummary } from '../types';
import { QuickSearch } from './QuickSearch';

interface AppShellProps {
    workspaces: WorkspaceSummary[];
    workspace: WorkspaceSummary | null;
    pages: PageSummary[];
    activePageId?: string;
    children: ReactNode;
}

export function AppShell({ workspaces, workspace, pages, activePageId, children }: AppShellProps) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const flashStatus = typeof page.flash?.status === 'string' ? page.flash.status : undefined;
    const flashError = typeof page.flash?.error === 'string' ? page.flash.error : undefined;

    const [desktopSidebarOpen, setDesktopSidebarOpen] = useState(true);
    const [mobileDrawerOpen, setMobileDrawerOpen] = useState(false);
    const [wsMenuOpen, setWsMenuOpen] = useState(false);
    const [createWsOpen, setCreateWsOpen] = useState(false);
    const [searchOpen, setSearchOpen] = useState(false);
    const [trashOpen, setTrashOpen] = useState(false);
    const [expanded, setExpanded] = useState<Record<string, boolean>>({});
    const [darkMode, setDarkMode] = useState(false);

    const newWsForm = useForm({ name: '', icon: '📝' });

    useEffect(() => {
        setDarkMode(document.documentElement.classList.contains('dark'));
    }, []);

    useEffect(() => {
        setMobileDrawerOpen(false);
    }, [activePageId, page.url]);

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                if (workspace) setSearchOpen((o) => !o);
            } else if (e.key === 'Escape' && mobileDrawerOpen) {
                setMobileDrawerOpen(false);
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [workspace, mobileDrawerOpen]);

    const toggleTheme = () => {
        const next = !darkMode;
        setDarkMode(next);
        document.documentElement.classList.toggle('dark', next);
        localStorage.setItem('notecraft-theme', next ? 'dark' : 'light');
    };

    const canEdit = workspace?.role === 'owner' || workspace?.role === 'editor';

    const createPage = async (parentId: string | null = null) => {
        if (!workspace || !canEdit) return;
        try {
            const res = await appFetch<{ page: { id: string } }>(
                `/app-api/workspaces/${workspace.id}/pages`,
                {
                    method: 'POST',
                    body: JSON.stringify({ title: 'Untitled', parent_id: parentId }),
                },
            );
            if (parentId) {
                setExpanded((prev) => ({ ...prev, [parentId]: true }));
            }
            setMobileDrawerOpen(false);
            router.visit(`/w/${workspace.slug}/pages/${res.page.id}`);
        } catch (err) {
            console.error(err);
        }
    };

    const restorePage = async (pageId: string) => {
        await appFetch(`/app-api/pages/${pageId}`, {
            method: 'PATCH',
            body: JSON.stringify({ is_archived: false }),
        });
        router.reload();
    };

    const deleteForever = async (pageId: string) => {
        await appFetch(`/app-api/pages/${pageId}`, { method: 'DELETE' });
        router.reload();
    };

    const activePages = pages.filter((p) => !p.is_archived);
    const archivedPages = pages.filter((p) => p.is_archived);
    const favoritePages = activePages.filter((p) => p.is_favorite);

    const childrenByParent = new Map<string | null, PageSummary[]>();
    for (const p of activePages) {
        const key = p.parent_id ?? null;
        const list = childrenByParent.get(key) ?? [];
        list.push(p);
        childrenByParent.set(key, list);
    }

    const renderTree = (parentId: string | null, depth = 0): ReactNode => {
        const items = childrenByParent.get(parentId) ?? [];
        return items.map((item) => {
            const kids = childrenByParent.get(item.id) ?? [];
            const isExpanded = expanded[item.id] ?? depth === 0;
            const isActive = item.id === activePageId;

            return (
                <div key={item.id}>
                    <div
                        className={`group flex items-center gap-1 rounded-md px-2 py-1.5 text-sm transition md:py-1 ${
                            isActive
                                ? 'bg-neutral-200/80 font-medium text-neutral-900 dark:bg-neutral-800 dark:text-white'
                                : 'text-neutral-600 hover:bg-neutral-200/50 dark:text-neutral-400 dark:hover:bg-neutral-800/60'
                        }`}
                        style={{ paddingLeft: `${8 + depth * 14}px` }}
                    >
                        <button
                            type="button"
                            onClick={() =>
                                setExpanded((prev) => ({ ...prev, [item.id]: !isExpanded }))
                            }
                            className={`flex h-6 w-6 shrink-0 items-center justify-center rounded text-[11px] text-neutral-400 hover:bg-neutral-300/60 md:h-4 md:w-4 md:text-[10px] dark:hover:bg-neutral-700 ${
                                kids.length === 0 ? 'invisible' : ''
                            }`}
                            aria-label="Toggle children"
                        >
                            {isExpanded ? '▾' : '▸'}
                        </button>
                        <Link
                            href={`/w/${workspace?.slug}/pages/${item.id}`}
                            onClick={() => setMobileDrawerOpen(false)}
                            className="flex min-w-0 flex-1 items-center gap-1.5 truncate py-0.5"
                        >
                            <span className="shrink-0 text-xs">{item.icon || '📄'}</span>
                            <span className="truncate">{item.title || 'Untitled'}</span>
                        </Link>
                        {canEdit && (
                            <button
                                type="button"
                                onClick={() => void createPage(item.id)}
                                title="Add sub-page"
                                className="flex h-6 w-6 shrink-0 items-center justify-center rounded text-neutral-400 opacity-70 hover:bg-neutral-300/70 hover:text-neutral-700 md:h-5 md:w-5 md:opacity-0 md:group-hover:opacity-100 dark:hover:bg-neutral-700 dark:hover:text-neutral-200"
                            >
                                +
                            </button>
                        )}
                    </div>
                    {kids.length > 0 && isExpanded && renderTree(item.id, depth + 1)}
                </div>
            );
        });
    };

    const sidebarContent = (
        <>
            {/* Workspace Switcher */}
            <div className="relative border-b border-neutral-200/70 p-2 dark:border-neutral-800">
                <div className="flex items-center justify-between gap-1">
                    <button
                        type="button"
                        onClick={() => setWsMenuOpen((o) => !o)}
                        className="flex min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-2 text-left text-sm font-semibold text-neutral-900 hover:bg-neutral-200/60 md:py-1.5 dark:text-neutral-100 dark:hover:bg-neutral-800"
                    >
                        <span className="shrink-0">{workspace?.icon || '📝'}</span>
                        <span className="truncate">{workspace?.name || 'Notecraft'}</span>
                        <span className="ml-auto text-xs text-neutral-400">▾</span>
                    </button>
                    {/* Close button: closes drawer on mobile, collapses rail on desktop */}
                    <button
                        type="button"
                        onClick={() => setMobileDrawerOpen(false)}
                        title="Close menu"
                        className="rounded p-2 text-sm text-neutral-400 hover:bg-neutral-200/60 hover:text-neutral-700 md:hidden dark:hover:bg-neutral-800"
                    >
                        ✕
                    </button>
                    <button
                        type="button"
                        onClick={() => setDesktopSidebarOpen(false)}
                        title="Collapse sidebar"
                        className="hidden rounded p-1.5 text-xs text-neutral-400 hover:bg-neutral-200/60 hover:text-neutral-700 md:inline-flex dark:hover:bg-neutral-800"
                    >
                        ⇤
                    </button>
                </div>

                {wsMenuOpen && (
                    <div className="absolute left-2 right-2 top-13 z-50 rounded-lg border border-neutral-200 bg-white p-1.5 shadow-xl dark:border-neutral-700 dark:bg-neutral-900">
                        <div className="truncate px-2 py-1 text-[11px] font-medium text-neutral-400">
                            {user?.email}
                        </div>
                        {workspaces.map((ws) => (
                            <Link
                                key={ws.id}
                                href={`/w/${ws.slug}`}
                                onClick={() => {
                                    setWsMenuOpen(false);
                                    setMobileDrawerOpen(false);
                                }}
                                className={`flex items-center gap-2 rounded-md px-2 py-2 text-sm md:py-1.5 ${
                                    ws.id === workspace?.id
                                        ? 'bg-indigo-50 font-medium text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300'
                                        : 'text-neutral-700 hover:bg-neutral-100 dark:text-neutral-300 dark:hover:bg-neutral-800'
                                }`}
                            >
                                <span>{ws.icon}</span>
                                <span className="truncate">{ws.name}</span>
                                <span className="ml-auto text-[10px] uppercase text-neutral-400">
                                    {ws.role}
                                </span>
                            </Link>
                        ))}
                        <hr className="my-1 border-neutral-200 dark:border-neutral-800" />
                        <button
                            type="button"
                            onClick={() => {
                                setWsMenuOpen(false);
                                setMobileDrawerOpen(false);
                                setCreateWsOpen(true);
                            }}
                            className="flex w-full items-center gap-2 rounded-md px-2 py-2 text-left text-sm text-neutral-600 hover:bg-neutral-100 md:py-1.5 dark:text-neutral-300 dark:hover:bg-neutral-800"
                        >
                            <span>＋</span>
                            <span>New workspace</span>
                        </button>
                    </div>
                )}
            </div>

            {/* Quick actions */}
            <div className="flex flex-col gap-0.5 p-2">
                {workspace && (
                    <button
                        type="button"
                        onClick={() => {
                            setMobileDrawerOpen(false);
                            setSearchOpen(true);
                        }}
                        className="flex items-center justify-between rounded-md px-2 py-2 text-sm text-neutral-600 hover:bg-neutral-200/60 md:py-1.5 dark:text-neutral-400 dark:hover:bg-neutral-800"
                    >
                        <span className="flex items-center gap-2">
                            <span>🔍</span>
                            <span>Search</span>
                        </span>
                        <kbd className="hidden rounded border border-neutral-200 px-1 text-[10px] text-neutral-400 sm:inline dark:border-neutral-700">
                            ⌘K
                        </kbd>
                    </button>
                )}
                <Link
                    href="/settings/integrations"
                    onClick={() => setMobileDrawerOpen(false)}
                    className="flex items-center gap-2 rounded-md px-2 py-2 text-sm text-neutral-600 hover:bg-neutral-200/60 md:py-1.5 dark:text-neutral-400 dark:hover:bg-neutral-800"
                >
                    <span>🔌</span>
                    <span>MCP Integrations</span>
                </Link>
                {workspace && (
                    <Link
                        href={`/w/${workspace.slug}/settings`}
                        onClick={() => setMobileDrawerOpen(false)}
                        className="flex items-center gap-2 rounded-md px-2 py-2 text-sm text-neutral-600 hover:bg-neutral-200/60 md:py-1.5 dark:text-neutral-400 dark:hover:bg-neutral-800"
                    >
                        <span>👥</span>
                        <span>Workspace & Members</span>
                    </Link>
                )}
            </div>

            {/* Pages & Favorites */}
            <div className="flex-1 overflow-y-auto px-2 pb-4">
                {favoritePages.length > 0 && (
                    <div className="mb-3">
                        <div className="px-2 py-1 text-[11px] font-semibold uppercase tracking-wider text-neutral-400">
                            Favorites
                        </div>
                        {favoritePages.map((fav) => (
                            <Link
                                key={fav.id}
                                href={`/w/${workspace?.slug}/pages/${fav.id}`}
                                onClick={() => setMobileDrawerOpen(false)}
                                className={`flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm md:py-1 ${
                                    fav.id === activePageId
                                        ? 'bg-neutral-200/80 font-medium text-neutral-900 dark:bg-neutral-800 dark:text-white'
                                        : 'text-neutral-600 hover:bg-neutral-200/50 dark:text-neutral-400 dark:hover:bg-neutral-800/60'
                                }`}
                            >
                                <span className="text-xs">{fav.icon || '📄'}</span>
                                <span className="truncate">{fav.title || 'Untitled'}</span>
                            </Link>
                        ))}
                    </div>
                )}

                <div className="flex items-center justify-between px-2 py-1">
                    <span className="text-[11px] font-semibold uppercase tracking-wider text-neutral-400">
                        Pages
                    </span>
                    {canEdit && (
                        <button
                            type="button"
                            onClick={() => void createPage(null)}
                            title="New page"
                            className="rounded px-1.5 py-0.5 text-sm text-neutral-400 hover:bg-neutral-200/70 hover:text-neutral-800 dark:hover:bg-neutral-800 dark:hover:text-neutral-200"
                        >
                            +
                        </button>
                    )}
                </div>

                <div className="flex flex-col gap-0.5">
                    {activePages.length === 0 ? (
                        <div className="px-2 py-2 text-xs text-neutral-400">No pages yet</div>
                    ) : (
                        renderTree(null, 0)
                    )}
                </div>

                {archivedPages.length > 0 && (
                    <div className="mt-4">
                        <button
                            type="button"
                            onClick={() => setTrashOpen((o) => !o)}
                            className="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-xs font-medium text-neutral-500 hover:bg-neutral-200/50 dark:text-neutral-400 dark:hover:bg-neutral-800"
                        >
                            <span>🗑️ Trash ({archivedPages.length})</span>
                            <span>{trashOpen ? '▾' : '▸'}</span>
                        </button>
                        {trashOpen && (
                            <div className="mt-1 flex flex-col gap-1 pl-2">
                                {archivedPages.map((p) => (
                                    <div
                                        key={p.id}
                                        className="flex items-center justify-between gap-1 rounded px-2 py-1.5 text-xs text-neutral-500 dark:text-neutral-400"
                                    >
                                        <span className="truncate">
                                            {p.icon || '📄'} {p.title}
                                        </span>
                                        {canEdit && (
                                            <div className="flex shrink-0 gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => void restorePage(p.id)}
                                                    className="rounded px-1.5 py-0.5 hover:bg-neutral-200 dark:hover:bg-neutral-700"
                                                    title="Restore"
                                                >
                                                    ↩
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => void deleteForever(p.id)}
                                                    className="rounded px-1.5 py-0.5 text-red-500 hover:bg-red-50 dark:hover:bg-red-950"
                                                    title="Delete forever"
                                                >
                                                    ✕
                                                </button>
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                )}
            </div>

            {/* Footer */}
            <div className="flex items-center justify-between border-t border-neutral-200/70 p-2 text-xs dark:border-neutral-800">
                <Link
                    href="/settings/account"
                    onClick={() => setMobileDrawerOpen(false)}
                    className="flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-neutral-600 hover:bg-neutral-200/60 dark:text-neutral-400 dark:hover:bg-neutral-800"
                >
                    <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-indigo-600 text-[10px] font-bold text-white">
                        {(user?.name || 'U').slice(0, 1).toUpperCase()}
                    </span>
                    <span className="truncate">{user?.name}</span>
                </Link>
                <div className="flex items-center gap-1">
                    <button
                        type="button"
                        onClick={toggleTheme}
                        title="Toggle dark mode"
                        className="rounded p-2 text-neutral-500 hover:bg-neutral-200/60 md:p-1.5 dark:hover:bg-neutral-800"
                    >
                        {darkMode ? '☀️' : '🌙'}
                    </button>
                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        title="Sign out"
                        className="rounded px-2 py-1.5 text-neutral-500 hover:bg-neutral-200/60 hover:text-red-600 dark:hover:bg-neutral-800"
                    >
                        Out
                    </Link>
                </div>
            </div>
        </>
    );

    return (
        <div className="flex h-dvh w-full overflow-hidden bg-white dark:bg-[#191919]">
            {/* Mobile Slide-Over Backdrop */}
            {mobileDrawerOpen && (
                <div
                    className="fixed inset-0 z-30 bg-black/50 backdrop-blur-xs md:hidden"
                    onClick={() => setMobileDrawerOpen(false)}
                />
            )}

            {/* Mobile Slide-Over Drawer */}
            <aside
                className={`fixed inset-y-0 left-0 z-40 flex w-72 max-w-[85vw] flex-col border-r border-neutral-200 bg-[#fbfbfa] shadow-2xl transition-transform duration-200 ease-out md:hidden dark:border-neutral-800 dark:bg-[#202020] ${
                    mobileDrawerOpen ? 'translate-x-0' : '-translate-x-full'
                }`}
            >
                {sidebarContent}
            </aside>

            {/* Desktop Collapsible Sidebar */}
            {desktopSidebarOpen && (
                <aside className="hidden w-64 shrink-0 flex-col border-r border-neutral-200 bg-[#fbfbfa] md:flex dark:border-neutral-800 dark:bg-[#202020]">
                    {sidebarContent}
                </aside>
            )}

            {/* Main content */}
            <div className="relative flex min-w-0 flex-1 flex-col overflow-hidden">
                {/* Mobile menu toggle (always available on mobile) */}
                <button
                    type="button"
                    onClick={() => setMobileDrawerOpen(true)}
                    aria-label="Open navigation menu"
                    className="fixed left-3 top-2.5 z-20 flex h-8 w-8 items-center justify-center rounded-md border border-neutral-200 bg-white/95 text-sm text-neutral-700 shadow-xs backdrop-blur-xs active:scale-95 md:hidden dark:border-neutral-700 dark:bg-neutral-900/95 dark:text-neutral-200"
                >
                    ☰
                </button>

                {/* Desktop re-open toggle when collapsed */}
                {!desktopSidebarOpen && (
                    <button
                        type="button"
                        onClick={() => setDesktopSidebarOpen(true)}
                        aria-label="Open sidebar"
                        className="absolute left-3 top-2.5 z-20 hidden h-8 w-8 items-center justify-center rounded-md border border-neutral-200 bg-white/90 text-xs text-neutral-600 shadow-xs hover:bg-neutral-100 md:flex dark:border-neutral-700 dark:bg-neutral-900/90 dark:text-neutral-300"
                    >
                        ☰
                    </button>
                )}

                {(flashStatus || flashError) && (
                    <div
                        className={`px-4 py-2 text-center text-xs font-medium ${
                            flashError
                                ? 'bg-red-50 text-red-700 dark:bg-red-950/60 dark:text-red-300'
                                : 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300'
                        }`}
                    >
                        {flashError || flashStatus}
                    </div>
                )}

                <main className="flex-1 overflow-y-auto overscroll-y-contain">{children}</main>
            </div>

            {workspace && (
                <QuickSearch
                    open={searchOpen}
                    onClose={() => setSearchOpen(false)}
                    workspaceId={workspace.id}
                    workspaceSlug={workspace.slug}
                />
            )}

            {createWsOpen && (
                <div
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-xs"
                    onClick={() => setCreateWsOpen(false)}
                >
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            newWsForm.post('/workspaces', {
                                onSuccess: () => {
                                    setCreateWsOpen(false);
                                    newWsForm.reset();
                                },
                            });
                        }}
                        onClick={(e) => e.stopPropagation()}
                        className="w-full max-w-md rounded-xl border border-neutral-200 bg-white p-5 shadow-2xl sm:p-6 dark:border-neutral-800 dark:bg-neutral-900"
                    >
                        <h3 className="text-base font-semibold">Create workspace</h3>
                        <p className="mt-1 text-xs text-neutral-500">
                            Organize team notes, wikis, and MCP integrations in a dedicated space.
                        </p>
                        <div className="mt-4 flex flex-col gap-3">
                            <div>
                                <label className="block text-xs font-medium text-neutral-600 dark:text-neutral-400">
                                    Icon
                                </label>
                                <input
                                    type="text"
                                    value={newWsForm.data.icon}
                                    onChange={(e) => newWsForm.setData('icon', e.target.value)}
                                    className="mt-1 w-20 rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-center text-base dark:border-neutral-700"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-neutral-600 dark:text-neutral-400">
                                    Workspace name
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={newWsForm.data.name}
                                    onChange={(e) => newWsForm.setData('name', e.target.value)}
                                    placeholder="Engineering Wiki"
                                    className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-base sm:text-sm dark:border-neutral-700"
                                />
                            </div>
                        </div>
                        <div className="mt-5 flex justify-end gap-2">
                            <button
                                type="button"
                                onClick={() => setCreateWsOpen(false)}
                                className="rounded-lg px-3 py-2 text-sm text-neutral-600 hover:bg-neutral-100 dark:text-neutral-400 dark:hover:bg-neutral-800"
                            >
                                Cancel
                            </button>
                            <button
                                type="submit"
                                disabled={newWsForm.processing}
                                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
                            >
                                Create
                            </button>
                        </div>
                    </form>
                </div>
            )}
        </div>
    );
}
