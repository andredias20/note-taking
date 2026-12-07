import { useEffect, useRef, useState } from 'react';
import { appFetch } from '../lib/csrf';
import type { Block, BlockType } from '../types';

interface BlockEditorProps {
    pageId: string;
    initialBlocks: Block[];
    readOnly: boolean;
    onSaveStatusChange: (status: 'saved' | 'saving' | 'error') => void;
}

const SLASH_COMMANDS: Array<{ type: BlockType; label: string; desc: string; icon: string }> = [
    { type: 'paragraph', label: 'Text', desc: 'Plain paragraph text', icon: 'T' },
    { type: 'heading_1', label: 'Heading 1', desc: 'Large section heading', icon: 'H1' },
    { type: 'heading_2', label: 'Heading 2', desc: 'Medium section heading', icon: 'H2' },
    { type: 'heading_3', label: 'Heading 3', desc: 'Small section heading', icon: 'H3' },
    { type: 'bullet_list', label: 'Bulleted List', desc: 'Simple bullet list item', icon: '•' },
    { type: 'numbered_list', label: 'Numbered List', desc: 'Ordered list item', icon: '1.' },
    { type: 'todo', label: 'To-do List', desc: 'Track tasks with a checkbox', icon: '☑' },
    { type: 'quote', label: 'Quote', desc: 'Capture a quote or highlight', icon: '❝' },
    { type: 'callout', label: 'Callout', desc: 'Stand-out info box', icon: '💡' },
    { type: 'code', label: 'Code Block', desc: 'Monospace code snippet', icon: '</>' },
    { type: 'toggle', label: 'Toggle List', desc: 'Collapsible section', icon: '▸' },
    { type: 'divider', label: 'Divider', desc: 'Horizontal separator line', icon: '―' },
];

const CODE_LANGUAGES = ['plaintext', 'go', 'typescript', 'javascript', 'sql', 'bash', 'json', 'yaml', 'markdown'];

function generateBlockId(): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
        return crypto.randomUUID();
    }
    const bytes = new Uint8Array(16);
    if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
        crypto.getRandomValues(bytes);
    } else {
        for (let i = 0; i < 16; i++) bytes[i] = Math.floor(Math.random() * 256);
    }
    bytes[6] = (bytes[6] & 0x0f) | 0x40;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

function makeBlock(type: BlockType = 'paragraph', content = '', position = 0): Block {
    const properties: Record<string, unknown> =
        type === 'todo'
            ? { checked: false }
            : type === 'code'
              ? { language: 'go' }
              : type === 'callout'
                ? { icon: '💡' }
                : type === 'toggle'
                  ? { open: true, details: '' }
                  : {};
    return {
        id: generateBlockId(),
        type,
        content,
        properties,
        position,
    };
}

export function BlockEditor({ pageId, initialBlocks, readOnly, onSaveStatusChange }: BlockEditorProps) {
    const [blocks, setBlocks] = useState<Block[]>(() =>
        initialBlocks.length > 0 ? initialBlocks : [makeBlock('paragraph', '', 0)],
    );
    const [focusedBlockId, setFocusedBlockId] = useState<string | null>(null);
    const [slashBlockId, setSlashBlockId] = useState<string | null>(null);
    const [slashFilter, setSlashFilter] = useState('');
    const [slashIdx, setSlashIdx] = useState(0);

    const inputRefs = useRef<Record<string, HTMLTextAreaElement | HTMLInputElement | null>>({});
    const dirtyRef = useRef(false);
    const saveTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

    useEffect(() => {
        if (saveTimerRef.current) {
            clearTimeout(saveTimerRef.current);
            saveTimerRef.current = null;
        }
        setBlocks(initialBlocks.length > 0 ? initialBlocks : [makeBlock('paragraph', '', 0)]);
        dirtyRef.current = false;
        setSlashBlockId(null);
        setFocusedBlockId(null);
        // Only reset local editor state when switching to a different page.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [pageId]);

    useEffect(() => {
        return () => {
            if (saveTimerRef.current) clearTimeout(saveTimerRef.current);
        };
    }, []);

    const scheduleSave = (nextBlocks: Block[]) => {
        if (readOnly) return;
        dirtyRef.current = true;
        onSaveStatusChange('saving');
        if (saveTimerRef.current) clearTimeout(saveTimerRef.current);

        saveTimerRef.current = setTimeout(async () => {
            try {
                await appFetch(`/app-api/pages/${pageId}/blocks`, {
                    method: 'PUT',
                    body: JSON.stringify({
                        blocks: nextBlocks.map((b, i) => ({
                            id: b.id,
                            type: b.type,
                            content: b.content,
                            properties: b.properties ?? {},
                            position: i,
                        })),
                    }),
                });
                dirtyRef.current = false;
                onSaveStatusChange('saved');
            } catch {
                onSaveStatusChange('error');
            }
        }, 450);
    };

    const updateBlocks = (updater: (prev: Block[]) => Block[]) => {
        setBlocks((prev) => {
            const next = updater(prev).map((b, i) => ({ ...b, position: i }));
            scheduleSave(next);
            return next;
        });
    };

    const focusBlock = (id: string) => {
        setFocusedBlockId(id);
        setTimeout(() => {
            const el = inputRefs.current[id];
            if (el) {
                el.focus();
                if ('setSelectionRange' in el) {
                    const len = el.value.length;
                    el.setSelectionRange(len, len);
                }
            }
        }, 15);
    };

    const filteredCommands = SLASH_COMMANDS.filter(
        (c) =>
            c.label.toLowerCase().includes(slashFilter.toLowerCase()) ||
            c.type.toLowerCase().includes(slashFilter.toLowerCase()),
    );

    const applySlashCommand = (blockId: string, type: BlockType) => {
        updateBlocks((prev) =>
            prev.map((b) => {
                if (b.id !== blockId) return b;
                const cleanContent = b.content.startsWith('/') ? '' : b.content;
                const props =
                    type === 'todo'
                        ? { checked: false }
                        : type === 'code'
                          ? { language: 'go' }
                          : type === 'callout'
                            ? { icon: '💡' }
                            : type === 'toggle'
                              ? { open: true, details: '' }
                              : {};
                return { ...b, type, content: cleanContent, properties: props };
            }),
        );
        setSlashBlockId(null);
        setSlashFilter('');
        setSlashIdx(0);
        if (type !== 'divider') focusBlock(blockId);
    };

    const insertBlockAfter = (index: number, type: BlockType = 'paragraph') => {
        const created = makeBlock(type, '', index + 1);
        updateBlocks((prev) => {
            const copy = [...prev];
            copy.splice(index + 1, 0, created);
            return copy;
        });
        focusBlock(created.id);
    };

    const removeBlock = (index: number) => {
        if (blocks.length <= 1) {
            updateBlocks(() => [makeBlock('paragraph', '', 0)]);
            return;
        }
        const prevId = blocks[Math.max(0, index - 1)]?.id;
        updateBlocks((prev) => prev.filter((_, i) => i !== index));
        if (prevId) focusBlock(prevId);
    };

    const moveBlock = (index: number, delta: -1 | 1) => {
        const target = index + delta;
        if (target < 0 || target >= blocks.length) return;
        updateBlocks((prev) => {
            const copy = [...prev];
            const [item] = copy.splice(index, 1);
            copy.splice(target, 0, item);
            return copy;
        });
    };

    const handleContentChange = (block: Block, value: string) => {
        if (value.startsWith('/')) {
            setSlashBlockId(block.id);
            setSlashFilter(value.slice(1));
            setSlashIdx(0);
        } else if (slashBlockId === block.id) {
            setSlashBlockId(null);
            setSlashFilter('');
        }

        updateBlocks((prev) => prev.map((b) => (b.id === block.id ? { ...b, content: value } : b)));
    };

    const handleKeyDown = (e: React.KeyboardEvent, block: Block, index: number) => {
        if (slashBlockId === block.id && filteredCommands.length > 0) {
            if (e.key === 'ArrowDown') {
                e.preventDefault();
                setSlashIdx((i) => (i + 1) % filteredCommands.length);
                return;
            }
            if (e.key === 'ArrowUp') {
                e.preventDefault();
                setSlashIdx((i) => (i - 1 + filteredCommands.length) % filteredCommands.length);
                return;
            }
            if (e.key === 'Enter') {
                e.preventDefault();
                applySlashCommand(block.id, filteredCommands[slashIdx].type);
                return;
            }
            if (e.key === 'Escape') {
                e.preventDefault();
                setSlashBlockId(null);
                return;
            }
        }

        if (e.key === 'Enter' && !e.shiftKey && block.type !== 'code') {
            e.preventDefault();
            const nextType: BlockType =
                block.type === 'bullet_list' || block.type === 'numbered_list' || block.type === 'todo'
                    ? block.type
                    : 'paragraph';
            insertBlockAfter(index, nextType);
        } else if (e.key === 'Backspace' && block.content === '' && blocks.length > 1) {
            e.preventDefault();
            removeBlock(index);
        } else if (e.key === 'ArrowUp' && index > 0 && block.type !== 'code') {
            const el = e.currentTarget as HTMLInputElement;
            if (el.selectionStart === 0) {
                e.preventDefault();
                focusBlock(blocks[index - 1].id);
            }
        } else if (e.key === 'ArrowDown' && index < blocks.length - 1 && block.type !== 'code') {
            const el = e.currentTarget as HTMLInputElement;
            if (el.selectionStart === el.value.length) {
                e.preventDefault();
                focusBlock(blocks[index + 1].id);
            }
        }
    };

    let numberedCounter = 0;

    return (
        <div className="flex flex-col gap-1 pb-28 sm:pb-32">
            {blocks.map((block, index) => {
                if (block.type === 'numbered_list') {
                    numberedCounter += 1;
                } else {
                    numberedCounter = 0;
                }

                const checked = Boolean(block.properties?.checked);
                const language = String(block.properties?.language || 'go');
                const calloutIcon = String(block.properties?.icon || '💡');
                const toggleOpen = Boolean(block.properties?.open ?? true);
                const toggleDetails = String(block.properties?.details || '');
                const isFocused = focusedBlockId === block.id;

                return (
                    <div
                        key={block.id}
                        onClick={() => !readOnly && setFocusedBlockId(block.id)}
                        className="group relative flex flex-col rounded-lg py-0.5 transition hover:bg-neutral-50/70 md:flex-row md:items-start md:gap-2 dark:hover:bg-neutral-800/30"
                    >
                        {/* Desktop Hover Gutter */}
                        {!readOnly && (
                            <div className="mt-1 hidden w-14 shrink-0 items-center justify-end gap-0.5 opacity-0 transition group-hover:opacity-100 md:flex">
                                <button
                                    type="button"
                                    onClick={() => insertBlockAfter(index, 'paragraph')}
                                    title="Add block below"
                                    className="rounded px-1 text-xs text-neutral-400 hover:bg-neutral-200 hover:text-neutral-700 dark:hover:bg-neutral-700 dark:hover:text-neutral-200"
                                >
                                    +
                                </button>
                                <button
                                    type="button"
                                    onClick={() => moveBlock(index, -1)}
                                    disabled={index === 0}
                                    title="Move up"
                                    className="rounded px-1 text-[10px] text-neutral-400 hover:bg-neutral-200 disabled:opacity-30 dark:hover:bg-neutral-700"
                                >
                                    ↑
                                </button>
                                <button
                                    type="button"
                                    onClick={() => moveBlock(index, 1)}
                                    disabled={index === blocks.length - 1}
                                    title="Move down"
                                    className="rounded px-1 text-[10px] text-neutral-400 hover:bg-neutral-200 disabled:opacity-30 dark:hover:bg-neutral-700"
                                >
                                    ↓
                                </button>
                                <button
                                    type="button"
                                    onClick={() => removeBlock(index)}
                                    title="Delete block"
                                    className="rounded px-1 text-[10px] text-neutral-400 hover:bg-red-100 hover:text-red-600 dark:hover:bg-red-950"
                                >
                                    ✕
                                </button>
                            </div>
                        )}

                        {/* Block Body */}
                        <div className="relative min-w-0 flex-1">
                            {block.type === 'divider' ? (
                                <div className="py-3">
                                    <hr className="border-neutral-200 dark:border-neutral-700" />
                                </div>
                            ) : block.type === 'code' ? (
                                <div className="my-1 overflow-hidden rounded-lg border border-neutral-200 bg-neutral-950 text-neutral-100 dark:border-neutral-800">
                                    <div className="flex items-center justify-between border-b border-neutral-800 px-3 py-1.5 text-xs text-neutral-400">
                                        <select
                                            disabled={readOnly}
                                            value={language}
                                            onChange={(e) =>
                                                updateBlocks((prev) =>
                                                    prev.map((b) =>
                                                        b.id === block.id
                                                            ? {
                                                                  ...b,
                                                                  properties: {
                                                                      ...b.properties,
                                                                      language: e.target.value,
                                                                  },
                                                              }
                                                            : b,
                                                    ),
                                                )
                                            }
                                            className="bg-transparent text-xs text-neutral-300 outline-none"
                                        >
                                            {CODE_LANGUAGES.map((lang) => (
                                                <option key={lang} value={lang} className="bg-neutral-900">
                                                    {lang}
                                                </option>
                                            ))}
                                        </select>
                                        <span className="text-[10px] uppercase tracking-wider text-neutral-500">
                                            Code
                                        </span>
                                    </div>
                                    <textarea
                                        ref={(el) => {
                                            inputRefs.current[block.id] = el;
                                        }}
                                        readOnly={readOnly}
                                        onFocus={() => setFocusedBlockId(block.id)}
                                        rows={Math.max(3, block.content.split('\n').length)}
                                        value={block.content}
                                        onChange={(e) => handleContentChange(block, e.target.value)}
                                        onKeyDown={(e) => handleKeyDown(e, block, index)}
                                        placeholder="Write code..."
                                        className="w-full resize-y bg-transparent p-3 font-mono text-sm leading-relaxed text-neutral-100 outline-none placeholder:text-neutral-600 sm:text-xs"
                                    />
                                </div>
                            ) : block.type === 'callout' ? (
                                <div className="my-1 flex items-start gap-3 rounded-lg border border-amber-200/80 bg-amber-50/70 p-3 dark:border-amber-900/50 dark:bg-amber-950/30">
                                    <span className="mt-0.5 text-base">{calloutIcon}</span>
                                    <textarea
                                        ref={(el) => {
                                            inputRefs.current[block.id] = el;
                                        }}
                                        readOnly={readOnly}
                                        onFocus={() => setFocusedBlockId(block.id)}
                                        rows={Math.max(1, Math.ceil(block.content.length / 60))}
                                        value={block.content}
                                        onChange={(e) => handleContentChange(block, e.target.value)}
                                        onKeyDown={(e) => handleKeyDown(e, block, index)}
                                        placeholder="Callout text..."
                                        className="w-full resize-none bg-transparent text-base leading-relaxed text-neutral-800 outline-none placeholder:text-neutral-400 sm:text-sm dark:text-neutral-200"
                                    />
                                </div>
                            ) : block.type === 'toggle' ? (
                                <div className="my-0.5 rounded-lg border border-neutral-200/70 px-3 py-2 dark:border-neutral-800">
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            onClick={() =>
                                                updateBlocks((prev) =>
                                                    prev.map((b) =>
                                                        b.id === block.id
                                                            ? {
                                                                  ...b,
                                                                  properties: {
                                                                      ...b.properties,
                                                                      open: !toggleOpen,
                                                                  },
                                                              }
                                                            : b,
                                                    ),
                                                )
                                            }
                                            className="p-1 text-xs text-neutral-500"
                                        >
                                            {toggleOpen ? '▾' : '▸'}
                                        </button>
                                        <input
                                            ref={(el) => {
                                                inputRefs.current[block.id] = el;
                                            }}
                                            readOnly={readOnly}
                                            onFocus={() => setFocusedBlockId(block.id)}
                                            value={block.content}
                                            onChange={(e) => handleContentChange(block, e.target.value)}
                                            onKeyDown={(e) => handleKeyDown(e, block, index)}
                                            placeholder="Toggle heading..."
                                            className="w-full bg-transparent text-base font-medium outline-none placeholder:text-neutral-400 sm:text-sm"
                                        />
                                    </div>
                                    {toggleOpen && (
                                        <textarea
                                            readOnly={readOnly}
                                            onFocus={() => setFocusedBlockId(block.id)}
                                            rows={2}
                                            value={toggleDetails}
                                            onChange={(e) =>
                                                updateBlocks((prev) =>
                                                    prev.map((b) =>
                                                        b.id === block.id
                                                            ? {
                                                                  ...b,
                                                                  properties: {
                                                                      ...b.properties,
                                                                      details: e.target.value,
                                                                  },
                                                              }
                                                            : b,
                                                    ),
                                                )
                                            }
                                            placeholder="Hidden toggle content..."
                                            className="mt-2 w-full resize-y border-t border-neutral-200/60 bg-transparent pt-2 pl-5 text-base text-neutral-600 outline-none placeholder:text-neutral-400 sm:text-sm dark:border-neutral-800 dark:text-neutral-400"
                                        />
                                    )}
                                </div>
                            ) : (
                                <div className="flex items-start gap-2">
                                    {block.type === 'bullet_list' && (
                                        <span className="mt-1.5 select-none pl-1 text-neutral-400">•</span>
                                    )}
                                    {block.type === 'numbered_list' && (
                                        <span className="mt-1 select-none pl-1 text-sm text-neutral-400">
                                            {numberedCounter}.
                                        </span>
                                    )}
                                    {block.type === 'todo' && (
                                        <input
                                            type="checkbox"
                                            disabled={readOnly}
                                            checked={checked}
                                            onChange={(e) =>
                                                updateBlocks((prev) =>
                                                    prev.map((b) =>
                                                        b.id === block.id
                                                            ? {
                                                                  ...b,
                                                                  properties: {
                                                                      ...b.properties,
                                                                      checked: e.target.checked,
                                                                  },
                                                              }
                                                            : b,
                                                    ),
                                                )
                                            }
                                            className="mt-1.5 h-5 w-5 rounded border-neutral-300 text-indigo-600 focus:ring-indigo-500 sm:h-4 sm:w-4"
                                        />
                                    )}
                                    <input
                                        ref={(el) => {
                                            inputRefs.current[block.id] = el;
                                        }}
                                        readOnly={readOnly}
                                        onFocus={() => setFocusedBlockId(block.id)}
                                        value={block.content}
                                        onChange={(e) => handleContentChange(block, e.target.value)}
                                        onKeyDown={(e) => handleKeyDown(e, block, index)}
                                        placeholder={
                                            readOnly
                                                ? ''
                                                : block.type === 'heading_1'
                                                  ? 'Heading 1'
                                                  : block.type === 'heading_2'
                                                    ? 'Heading 2'
                                                    : block.type === 'heading_3'
                                                      ? 'Heading 3'
                                                      : "Type '/' for commands..."
                                        }
                                        className={`w-full bg-transparent outline-none placeholder:text-neutral-300 dark:placeholder:text-neutral-600 ${
                                            block.type === 'heading_1'
                                                ? 'pt-3 pb-1 text-xl font-bold tracking-tight sm:pt-4 sm:text-2xl'
                                                : block.type === 'heading_2'
                                                  ? 'pt-2.5 pb-0.5 text-lg font-semibold tracking-tight sm:pt-3 sm:text-xl'
                                                  : block.type === 'heading_3'
                                                    ? 'pt-2 text-base font-semibold sm:text-lg'
                                                    : block.type === 'quote'
                                                      ? 'border-l-3 border-neutral-300 py-1 pl-3 text-base italic text-neutral-600 dark:border-neutral-600 dark:text-neutral-300'
                                                      : block.type === 'todo' && checked
                                                        ? 'py-0.5 text-base text-neutral-400 line-through'
                                                        : 'py-0.5 text-base leading-relaxed'
                                        }`}
                                    />
                                </div>
                            )}

                            {/* Mobile Touch Block Toolbar (shown for focused block on < md) */}
                            {!readOnly && isFocused && (
                                <div className="mt-1.5 flex items-center gap-1 md:hidden">
                                    <button
                                        type="button"
                                        onMouseDown={(e) => {
                                            e.preventDefault();
                                            setSlashBlockId((cur) => (cur === block.id ? null : block.id));
                                            setSlashFilter('');
                                            setSlashIdx(0);
                                        }}
                                        className="rounded-md border border-neutral-200 bg-neutral-50 px-2.5 py-1 text-xs font-medium text-neutral-600 active:bg-neutral-200 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-300"
                                    >
                                        / Type
                                    </button>
                                    <button
                                        type="button"
                                        onMouseDown={(e) => {
                                            e.preventDefault();
                                            insertBlockAfter(index, 'paragraph');
                                        }}
                                        className="rounded-md border border-neutral-200 bg-neutral-50 px-2.5 py-1 text-xs text-neutral-600 active:bg-neutral-200 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-300"
                                    >
                                        + Below
                                    </button>
                                    <button
                                        type="button"
                                        disabled={index === 0}
                                        onMouseDown={(e) => {
                                            e.preventDefault();
                                            moveBlock(index, -1);
                                        }}
                                        className="rounded-md border border-neutral-200 bg-neutral-50 px-2 py-1 text-xs text-neutral-600 disabled:opacity-30 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-300"
                                    >
                                        ↑
                                    </button>
                                    <button
                                        type="button"
                                        disabled={index === blocks.length - 1}
                                        onMouseDown={(e) => {
                                            e.preventDefault();
                                            moveBlock(index, 1);
                                        }}
                                        className="rounded-md border border-neutral-200 bg-neutral-50 px-2 py-1 text-xs text-neutral-600 disabled:opacity-30 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-300"
                                    >
                                        ↓
                                    </button>
                                    <button
                                        type="button"
                                        onMouseDown={(e) => {
                                            e.preventDefault();
                                            removeBlock(index);
                                        }}
                                        className="ml-auto rounded-md border border-red-200/80 bg-red-50/70 px-2.5 py-1 text-xs text-red-600 active:bg-red-100 dark:border-red-900/60 dark:bg-red-950/40 dark:text-red-400"
                                    >
                                        Delete
                                    </button>
                                </div>
                            )}

                            {/* Floating Slash Command Palette */}
                            {slashBlockId === block.id && !readOnly && (
                                <div className="absolute left-0 top-full z-40 mt-1 max-h-64 w-64 max-w-[calc(100vw-2rem)] overflow-y-auto rounded-xl border border-neutral-200 bg-white p-1.5 shadow-xl dark:border-neutral-700 dark:bg-neutral-900">
                                    <div className="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-neutral-400">
                                        Basic Blocks
                                    </div>
                                    {filteredCommands.length === 0 ? (
                                        <div className="px-2 py-2 text-xs text-neutral-400">No matching blocks</div>
                                    ) : (
                                        filteredCommands.map((cmd, cIdx) => (
                                            <button
                                                key={cmd.type}
                                                type="button"
                                                onMouseDown={(e) => {
                                                    e.preventDefault();
                                                    applySlashCommand(block.id, cmd.type);
                                                }}
                                                className={`flex w-full items-center gap-2.5 rounded-lg px-2 py-2 text-left text-xs transition sm:py-1.5 ${
                                                    cIdx === slashIdx
                                                        ? 'bg-indigo-50 text-indigo-900 dark:bg-indigo-950/60 dark:text-indigo-200'
                                                        : 'text-neutral-700 hover:bg-neutral-100 dark:text-neutral-300 dark:hover:bg-neutral-800'
                                                }`}
                                            >
                                                <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded border border-neutral-200 bg-white text-[11px] font-semibold dark:border-neutral-700 dark:bg-neutral-800">
                                                    {cmd.icon}
                                                </span>
                                                <div className="min-w-0">
                                                    <div className="font-medium">{cmd.label}</div>
                                                    <div className="truncate text-[10px] text-neutral-400">
                                                        {cmd.desc}
                                                    </div>
                                                </div>
                                            </button>
                                        ))
                                    )}
                                </div>
                            )}
                        </div>
                    </div>
                );
            })}

            {!readOnly && (
                <button
                    type="button"
                    onClick={() => insertBlockAfter(blocks.length - 1, 'paragraph')}
                    className="mt-2 self-start rounded-md px-2 py-2 text-xs text-neutral-400 hover:bg-neutral-100 hover:text-neutral-600 md:ml-16 md:py-1 dark:hover:bg-neutral-800 dark:hover:text-neutral-300"
                >
                    + Add a block (or type / anywhere)
                </button>
            )}
        </div>
    );
}
