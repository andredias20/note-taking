import { Head, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { AppShell } from '../../components/AppShell';
import { BlockEditor } from '../../components/BlockEditor';
import { appFetch } from '../../lib/csrf';
import type { Block, PageDetail, PageSummary, WorkspaceSummary } from '../../types';

interface PageEditorProps {
    workspaces: WorkspaceSummary[];
    workspace: WorkspaceSummary;
    pages: PageSummary[];
    activePage: PageDetail | null;
    blocks: Block[];
}

const COVER_PRESETS = [
    'from-indigo-500 via-purple-500 to-pink-500',
    'from-emerald-500 via-teal-500 to-cyan-500',
    'from-amber-400 via-orange-500 to-rose-500',
    'from-slate-700 via-slate-800 to-neutral-900',
    'from-sky-400 via-blue-500 to-indigo-600',
];

const ICON_PRESETS = ['📄', '✨', '📝', '🚀', '📚', '💡', '🔥', '🧠', '🎯', '⚡', '🛠️', '📌'];

export default function PageEditor({
    workspaces,
    workspace,
    pages,
    activePage,
    blocks,
}: PageEditorProps) {
    const canEdit = workspace.role === 'owner' || workspace.role === 'editor';
    const [title, setTitle] = useState(activePage?.title ?? '');
    const [icon, setIcon] = useState(activePage?.icon ?? '📄');
    const [cover, setCover] = useState<string | null>(activePage?.cover_color ?? null);
    const [isFavorite, setIsFavorite] = useState(activePage?.is_favorite ?? false);
    const [saveStatus, setSaveStatus] = useState<'saved' | 'saving' | 'error'>('saved');
    const [iconPickerOpen, setIconPickerOpen] = useState(false);
    const [coverPickerOpen, setCoverPickerOpen] = useState(false);

    const titleTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

    useEffect(() => {
        setTitle(activePage?.title ?? '');
        setIcon(activePage?.icon ?? '📄');
        setCover(activePage?.cover_color ?? null);
        setIsFavorite(activePage?.is_favorite ?? false);
        setSaveStatus('saved');
    }, [activePage?.id]);

    const patchPage = async (patch: Record<string, unknown>, reloadSidebar = false) => {
        if (!activePage || !canEdit) return;
        setSaveStatus('saving');
        try {
            await appFetch(`/app-api/pages/${activePage.id}`, {
                method: 'PATCH',
                body: JSON.stringify(patch),
            });
            setSaveStatus('saved');
            if (reloadSidebar) router.reload({ only: ['pages'] });
        } catch {
            setSaveStatus('error');
        }
    };

    const handleTitleChange = (val: string) => {
        setTitle(val);
        if (!activePage || !canEdit) return;
        setSaveStatus('saving');
        if (titleTimer.current) clearTimeout(titleTimer.current);
        titleTimer.current = setTimeout(() => {
            void patchPage({ title: val || 'Untitled' }, true);
        }, 450);
    };

    const handleArchive = async () => {
        if (!activePage || !canEdit) return;
        await appFetch(`/app-api/pages/${activePage.id}`, { method: 'DELETE' });
        router.visit(`/w/${workspace.slug}`);
    };

    const createFirstPage = async () => {
        const res = await appFetch<{ page: { id: string } }>(
            `/app-api/workspaces/${workspace.id}/pages`,
            {
                method: 'POST',
                body: JSON.stringify({ title: 'Untitled' }),
            },
        );
        router.visit(`/w/${workspace.slug}/pages/${res.page.id}`);
    };

    return (
        <AppShell
            workspaces={workspaces}
            workspace={workspace}
            pages={pages}
            activePageId={activePage?.id}
        >
            <Head title={`${activePage ? title || 'Untitled' : workspace.name} — Notecraft`} />

            {!activePage ? (
                <div className="flex h-full flex-col items-center justify-center p-6 text-center">
                    <div className="text-4xl">📄</div>
                    <h2 className="mt-3 text-lg font-semibold">This workspace has no active pages</h2>
                    <p className="mt-1 max-w-xs text-sm text-neutral-500">
                        Create your first note to start writing with blocks and slash commands.
                    </p>
                    {canEdit && (
                        <button
                            type="button"
                            onClick={() => void createFirstPage()}
                            className="mt-5 rounded-lg bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-indigo-700"
                        >
                            + New Page
                        </button>
                    )}
                </div>
            ) : (
                <div className="flex flex-col">
                    {/* Top bar (pl-14 on mobile so fixed ☰ button never overlaps breadcrumbs) */}
                    <header className="sticky top-0 z-10 flex items-center justify-between gap-2 border-b border-neutral-200/70 bg-white/90 py-2.5 pl-14 pr-3 backdrop-blur-sm sm:pr-6 md:pl-12 dark:border-neutral-800/80 dark:bg-[#191919]/90">
                        <div className="flex min-w-0 items-center gap-1.5 text-sm text-neutral-500">
                            <span className="hidden truncate sm:inline">{workspace.name}</span>
                            <span className="hidden sm:inline">/</span>
                            <span className="flex min-w-0 items-center gap-1.5 truncate font-medium text-neutral-900 dark:text-neutral-100">
                                <span className="shrink-0">{icon}</span>
                                <span className="truncate">{title || 'Untitled'}</span>
                            </span>
                        </div>

                        <div className="flex shrink-0 items-center gap-1.5 text-xs sm:gap-2">
                            <span
                                className={`rounded-full px-2 py-0.5 text-[11px] font-medium sm:px-2.5 sm:text-xs ${
                                    !canEdit
                                        ? 'bg-neutral-100 text-neutral-500 dark:bg-neutral-800'
                                        : saveStatus === 'saving'
                                          ? 'bg-amber-50 text-amber-700 dark:bg-amber-950/60 dark:text-amber-300'
                                          : saveStatus === 'error'
                                            ? 'bg-red-50 text-red-700 dark:bg-red-950/60 dark:text-red-300'
                                            : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                                }`}
                            >
                                {!canEdit
                                    ? 'View only'
                                    : saveStatus === 'saving'
                                      ? 'Saving...'
                                      : saveStatus === 'error'
                                        ? 'Failed'
                                        : 'Saved'}
                            </span>

                            {canEdit && (
                                <>
                                    <button
                                        type="button"
                                        onClick={() => {
                                            const next = !isFavorite;
                                            setIsFavorite(next);
                                            void patchPage({ is_favorite: next }, true);
                                        }}
                                        title={isFavorite ? 'Remove from favorites' : 'Add to favorites'}
                                        className="rounded-md p-1.5 text-sm hover:bg-neutral-100 dark:hover:bg-neutral-800"
                                    >
                                        {isFavorite ? '⭐' : '☆'}
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => void handleArchive()}
                                        title="Move to trash"
                                        className="rounded-md p-1.5 text-neutral-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950"
                                    >
                                        🗑️
                                    </button>
                                </>
                            )}
                        </div>
                    </header>

                    {/* Cover Banner */}
                    {cover && <div className={`h-24 w-full bg-gradient-to-r sm:h-36 ${cover}`} />}

                    {/* Editor Canvas */}
                    <div className="mx-auto w-full max-w-3xl px-4 pt-6 sm:px-8 sm:pt-10">
                        {/* Icon & Cover Controls */}
                        {canEdit && (
                            <div className="mb-3 flex flex-wrap items-center gap-2 text-xs text-neutral-400 md:pl-16">
                                <div className="relative">
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setCoverPickerOpen(false);
                                            setIconPickerOpen((o) => !o);
                                        }}
                                        className="rounded px-2 py-1.5 hover:bg-neutral-100 hover:text-neutral-700 dark:hover:bg-neutral-800 dark:hover:text-neutral-200"
                                    >
                                        {icon} Change icon
                                    </button>
                                    {iconPickerOpen && (
                                        <div className="absolute left-0 top-9 z-30 flex w-60 max-w-[calc(100vw-2rem)] flex-wrap gap-1 rounded-xl border border-neutral-200 bg-white p-2 shadow-lg dark:border-neutral-700 dark:bg-neutral-900">
                                            {ICON_PRESETS.map((em) => (
                                                <button
                                                    key={em}
                                                    type="button"
                                                    onClick={() => {
                                                        setIcon(em);
                                                        setIconPickerOpen(false);
                                                        void patchPage({ icon: em }, true);
                                                    }}
                                                    className="rounded p-2 text-base hover:bg-neutral-100 dark:hover:bg-neutral-800"
                                                >
                                                    {em}
                                                </button>
                                            ))}
                                        </div>
                                    )}
                                </div>

                                <div className="relative">
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setIconPickerOpen(false);
                                            setCoverPickerOpen((o) => !o);
                                        }}
                                        className="rounded px-2 py-1.5 hover:bg-neutral-100 hover:text-neutral-700 dark:hover:bg-neutral-800 dark:hover:text-neutral-200"
                                    >
                                        🎨 {cover ? 'Change cover' : 'Add cover'}
                                    </button>
                                    {coverPickerOpen && (
                                        <div className="absolute left-0 top-9 z-30 flex flex-wrap items-center gap-2 rounded-xl border border-neutral-200 bg-white p-2.5 shadow-lg max-w-[calc(100vw-2rem)] dark:border-neutral-700 dark:bg-neutral-900">
                                            {COVER_PRESETS.map((preset) => (
                                                <button
                                                    key={preset}
                                                    type="button"
                                                    onClick={() => {
                                                        setCover(preset);
                                                        setCoverPickerOpen(false);
                                                        void patchPage({ cover_color: preset });
                                                    }}
                                                    className={`h-7 w-11 rounded bg-gradient-to-r ${preset}`}
                                                />
                                            ))}
                                            {cover && (
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        setCover(null);
                                                        setCoverPickerOpen(false);
                                                        void patchPage({ cover_color: null });
                                                    }}
                                                    className="rounded px-2 py-1 text-xs text-red-500 hover:bg-red-50 dark:hover:bg-red-950"
                                                >
                                                    Remove
                                                </button>
                                            )}
                                        </div>
                                    )}
                                </div>
                            </div>
                        )}

                        {/* Page Title */}
                        <div className="mb-5 flex items-center gap-2.5 sm:mb-6 sm:gap-3 md:pl-16">
                            <span className="shrink-0 text-2xl sm:text-4xl">{icon}</span>
                            <input
                                type="text"
                                readOnly={!canEdit}
                                value={title}
                                onChange={(e) => handleTitleChange(e.target.value)}
                                placeholder="Untitled"
                                className="min-w-0 flex-1 bg-transparent text-2xl font-bold tracking-tight text-neutral-900 outline-none placeholder:text-neutral-300 sm:text-4xl dark:text-white dark:placeholder:text-neutral-600"
                            />
                        </div>

                        {/* Notion-like Block Editor */}
                        <BlockEditor
                            pageId={activePage.id}
                            initialBlocks={blocks}
                            readOnly={!canEdit}
                            onSaveStatusChange={setSaveStatus}
                        />
                    </div>
                </div>
            )}
        </AppShell>
    );
}
