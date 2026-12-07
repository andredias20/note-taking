import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { appFetch } from '../lib/csrf';

interface SearchResult {
    id: string;
    title: string;
    icon: string | null;
    snippet: string;
}

interface QuickSearchProps {
    open: boolean;
    onClose: () => void;
    workspaceId: string;
    workspaceSlug: string;
}

export function QuickSearch({ open, onClose, workspaceId, workspaceSlug }: QuickSearchProps) {
    const [query, setQuery] = useState('');
    const [results, setResults] = useState<SearchResult[]>([]);
    const [selectedIndex, setSelectedIndex] = useState(0);
    const [loading, setLoading] = useState(false);
    const inputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        if (!open) return;
        setQuery('');
        setSelectedIndex(0);
        setTimeout(() => inputRef.current?.focus(), 20);
    }, [open]);

    useEffect(() => {
        if (!open) return;
        let cancelled = false;
        const timer = setTimeout(async () => {
            setLoading(true);
            try {
                const data = await appFetch<{ results: SearchResult[] }>(
                    `/app-api/workspaces/${workspaceId}/search?q=${encodeURIComponent(query)}`,
                );
                if (!cancelled) {
                    setResults(data.results ?? []);
                    setSelectedIndex(0);
                }
            } catch {
                if (!cancelled) setResults([]);
            } finally {
                if (!cancelled) setLoading(false);
            }
        }, 120);

        return () => {
            cancelled = true;
            clearTimeout(timer);
        };
    }, [open, query, workspaceId]);

    if (!open) return null;

    const navigateTo = (pageId: string) => {
        onClose();
        router.visit(`/w/${workspaceSlug}/pages/${pageId}`);
    };

    const handleKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'Escape') {
            onClose();
        } else if (e.key === 'ArrowDown') {
            e.preventDefault();
            setSelectedIndex((i) => Math.min(i + 1, Math.max(results.length - 1, 0)));
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setSelectedIndex((i) => Math.max(i - 1, 0));
        } else if (e.key === 'Enter' && results[selectedIndex]) {
            e.preventDefault();
            navigateTo(results[selectedIndex].id);
        }
    };

    return (
        <div
            className="fixed inset-0 z-50 flex items-start justify-center bg-black/50 px-3 pt-12 backdrop-blur-xs sm:pt-24"
            onClick={onClose}
        >
            <div
                className="w-full max-w-xl overflow-hidden rounded-xl border border-neutral-200 bg-white shadow-2xl dark:border-neutral-800 dark:bg-neutral-900"
                onClick={(e) => e.stopPropagation()}
                onKeyDown={handleKeyDown}
            >
                <div className="flex items-center gap-3 border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
                    <span className="text-neutral-400">🔍</span>
                    <input
                        ref={inputRef}
                        type="text"
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        placeholder="Search pages and content..."
                        className="w-full bg-transparent text-base text-neutral-900 outline-none placeholder:text-neutral-400 sm:text-sm dark:text-neutral-100"
                    />
                    <button
                        type="button"
                        onClick={onClose}
                        className="rounded border border-neutral-200 px-2 py-0.5 text-[11px] text-neutral-400 dark:border-neutral-700"
                    >
                        ESC
                    </button>
                </div>

                <div className="max-h-[60dvh] overflow-y-auto p-2 sm:max-h-80">
                    {loading && (
                        <div className="px-3 py-4 text-center text-xs text-neutral-400">Searching...</div>
                    )}
                    {!loading && results.length === 0 && (
                        <div className="px-3 py-6 text-center text-sm text-neutral-400">
                            No matching pages found.
                        </div>
                    )}
                    {!loading &&
                        results.map((item, idx) => (
                            <button
                                key={item.id}
                                type="button"
                                onClick={() => navigateTo(item.id)}
                                onMouseEnter={() => setSelectedIndex(idx)}
                                className={`flex w-full flex-col gap-0.5 rounded-lg px-3 py-2.5 text-left transition sm:py-2 ${
                                    idx === selectedIndex
                                        ? 'bg-indigo-50 text-indigo-950 dark:bg-indigo-950/60 dark:text-indigo-100'
                                        : 'text-neutral-700 hover:bg-neutral-100 dark:text-neutral-300 dark:hover:bg-neutral-800'
                                }`}
                            >
                                <div className="flex items-center gap-2 text-sm font-medium">
                                    <span>{item.icon || '📄'}</span>
                                    <span className="truncate">{item.title || 'Untitled'}</span>
                                </div>
                                {item.snippet && (
                                    <p className="truncate pl-6 text-xs text-neutral-500 dark:text-neutral-400">
                                        {item.snippet}
                                    </p>
                                )}
                            </button>
                        ))}
                </div>
            </div>
        </div>
    );
}
