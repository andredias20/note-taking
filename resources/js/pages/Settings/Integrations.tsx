import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { AppShell } from '../../components/AppShell';
import type {
    IntegrationTokenView,
    McpAuditLog,
    PageSummary,
    SharedProps,
    WorkspaceSummary,
} from '../../types';

interface IntegrationsProps {
    workspaces: WorkspaceSummary[];
    workspace: WorkspaceSummary | null;
    pages: PageSummary[];
    tokens: IntegrationTokenView[];
    auditLogs: McpAuditLog[];
}

const ALL_SCOPES = [
    { id: 'workspaces:read', label: 'workspaces:read', desc: 'List workspaces' },
    { id: 'pages:read', label: 'pages:read', desc: 'List, search, and read pages & resources' },
    { id: 'pages:write', label: 'pages:write', desc: 'Create, update, and archive pages' },
    { id: 'blocks:write', label: 'blocks:write', desc: 'Append, edit, and delete blocks' },
];

export default function Integrations({
    workspaces,
    workspace,
    pages,
    tokens,
    auditLogs,
}: IntegrationsProps) {
    const page = usePage<SharedProps>();
    const mcpEndpoint = page.props.mcpEndpoint;
    const newToken = typeof page.flash?.newToken === 'string' ? page.flash.newToken : null;
    const [copied, setCopied] = useState<'token' | 'config' | null>(null);

    const form = useForm({
        name: '',
        workspace_id: '',
        scopes: ['workspaces:read', 'pages:read', 'pages:write', 'blocks:write'] as string[],
        expires_in_days: 90,
    });

    const toggleScope = (scope: string) => {
        const has = form.data.scopes.includes(scope);
        form.setData(
            'scopes',
            has ? form.data.scopes.filter((s) => s !== scope) : [...form.data.scopes, scope],
        );
    };

    const mcpConfigJson = JSON.stringify(
        {
            mcpServers: {
                notecraft: {
                    url: mcpEndpoint,
                    headers: {
                        Authorization: `Bearer ${newToken || 'ntk_your_integration_token'}`,
                    },
                },
            },
        },
        null,
        2,
    );

    const copyText = async (text: string, which: 'token' | 'config') => {
        await navigator.clipboard.writeText(text);
        setCopied(which);
        setTimeout(() => setCopied(null), 2000);
    };

    return (
        <AppShell workspaces={workspaces} workspace={workspace} pages={pages}>
            <Head title="MCP Integrations — Notecraft" />
            <div className="mx-auto max-w-4xl px-4 py-6 pt-14 sm:px-8 md:py-10">
                <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
                    <div>
                        <h1 className="text-xl font-bold tracking-tight sm:text-2xl">MCP Integrations</h1>
                        <p className="mt-1 text-sm text-neutral-500">
                            Create scoped Bearer tokens to connect AI agents to Notecraft&apos;s built-in
                            MCP server.
                        </p>
                    </div>
                    <code className="break-all rounded-lg border border-neutral-200 bg-neutral-50 px-3 py-1.5 font-mono text-xs text-neutral-700 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-300">
                        POST {mcpEndpoint}
                    </code>
                </div>

                {/* One-time Token Reveal */}
                {newToken && (
                    <div className="mt-6 rounded-xl border border-emerald-300 bg-emerald-50/80 p-5 dark:border-emerald-800 dark:bg-emerald-950/40">
                        <div className="flex items-center justify-between gap-2">
                            <h2 className="text-sm font-semibold text-emerald-900 dark:text-emerald-200">
                                🔑 Copy your new MCP integration token
                            </h2>
                            <button
                                type="button"
                                onClick={() => void copyText(newToken, 'token')}
                                className="rounded-md bg-emerald-600 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-700"
                            >
                                {copied === 'token' ? 'Copied!' : 'Copy token'}
                            </button>
                        </div>
                        <p className="mt-1 text-xs text-emerald-800/80 dark:text-emerald-300/80">
                            For security, this token is hashed with SHA-256 and will never be displayed again.
                        </p>
                        <pre className="mt-3 overflow-x-auto rounded-lg bg-neutral-950 p-3 font-mono text-xs text-emerald-300">
                            {newToken}
                        </pre>
                    </div>
                )}

                <div className="mt-6 grid gap-6 lg:grid-cols-2">
                    {/* Create Token Form */}
                    <section className="rounded-xl border border-neutral-200 p-6 dark:border-neutral-800">
                        <h2 className="text-base font-semibold">Generate Integration Token</h2>
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                form.post('/settings/integrations/tokens', {
                                    onSuccess: () => form.reset('name'),
                                });
                            }}
                            className="mt-4 flex flex-col gap-4"
                        >
                            <div>
                                <label className="block text-xs font-medium text-neutral-500">
                                    Token name
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    placeholder="Claude Desktop / Cursor / T3 Code"
                                    className="mt-1 w-full rounded-lg border border-neutral-300 bg-transparent px-3 py-2 text-sm dark:border-neutral-700"
                                />
                                {form.errors.name && (
                                    <p className="mt-1 text-xs text-red-600">{form.errors.name}</p>
                                )}
                            </div>

                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="block text-xs font-medium text-neutral-500">
                                        Workspace scope
                                    </label>
                                    <select
                                        value={form.data.workspace_id}
                                        onChange={(e) => form.setData('workspace_id', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-neutral-300 bg-white px-3 py-2 text-sm dark:border-neutral-700 dark:bg-neutral-900"
                                    >
                                        <option value="">All my workspaces</option>
                                        {workspaces.map((ws) => (
                                            <option key={ws.id} value={ws.id}>
                                                {ws.icon} {ws.name}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-neutral-500">
                                        Expiration
                                    </label>
                                    <select
                                        value={form.data.expires_in_days}
                                        onChange={(e) =>
                                            form.setData('expires_in_days', Number(e.target.value))
                                        }
                                        className="mt-1 w-full rounded-lg border border-neutral-300 bg-white px-3 py-2 text-sm dark:border-neutral-700 dark:bg-neutral-900"
                                    >
                                        <option value={7}>7 days</option>
                                        <option value={30}>30 days</option>
                                        <option value={90}>90 days</option>
                                        <option value={365}>1 year</option>
                                        <option value={0}>Never expires</option>
                                    </select>
                                </div>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-neutral-500">Scopes</label>
                                <div className="mt-2 flex flex-col gap-2">
                                    {ALL_SCOPES.map((s) => (
                                        <label
                                            key={s.id}
                                            className="flex items-start gap-2.5 rounded-lg border border-neutral-200/70 px-3 py-2 text-xs dark:border-neutral-800"
                                        >
                                            <input
                                                type="checkbox"
                                                checked={form.data.scopes.includes(s.id)}
                                                onChange={() => toggleScope(s.id)}
                                                className="mt-0.5 rounded border-neutral-300 text-indigo-600"
                                            />
                                            <div>
                                                <div className="font-mono font-medium">{s.label}</div>
                                                <div className="text-neutral-500">{s.desc}</div>
                                            </div>
                                        </label>
                                    ))}
                                </div>
                                {form.errors.scopes && (
                                    <p className="mt-1 text-xs text-red-600">{form.errors.scopes}</p>
                                )}
                            </div>

                            <button
                                type="submit"
                                disabled={form.processing}
                                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
                            >
                                Generate Token
                            </button>
                        </form>
                    </section>

                    {/* MCP Client Config */}
                    <section className="flex flex-col rounded-xl border border-neutral-200 p-6 dark:border-neutral-800">
                        <div className="flex items-center justify-between">
                            <h2 className="text-base font-semibold">MCP Client Configuration</h2>
                            <button
                                type="button"
                                onClick={() => void copyText(mcpConfigJson, 'config')}
                                className="rounded-md border border-neutral-200 px-2.5 py-1 text-xs hover:bg-neutral-100 dark:border-neutral-700 dark:hover:bg-neutral-800"
                            >
                                {copied === 'config' ? 'Copied!' : 'Copy JSON'}
                            </button>
                        </div>
                        <p className="mt-1 text-xs text-neutral-500">
                            Use this Streamable HTTP config in Claude Desktop, Cursor, T3 Code, or any
                            MCP-compatible client.
                        </p>
                        <pre className="mt-4 flex-1 overflow-x-auto rounded-lg bg-neutral-950 p-4 font-mono text-xs leading-relaxed text-neutral-200">
                            {mcpConfigJson}
                        </pre>
                    </section>
                </div>

                {/* Tokens Table */}
                <section className="mt-8 rounded-xl border border-neutral-200 p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">Integration Tokens ({tokens.length})</h2>
                    {tokens.length === 0 ? (
                        <p className="mt-3 text-sm text-neutral-500">No integration tokens created yet.</p>
                    ) : (
                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="border-b border-neutral-200 text-neutral-500 dark:border-neutral-800">
                                    <tr>
                                        <th className="pb-2 font-medium">Name</th>
                                        <th className="pb-2 font-medium">Prefix</th>
                                        <th className="pb-2 font-medium">Workspace</th>
                                        <th className="pb-2 font-medium">Scopes</th>
                                        <th className="pb-2 font-medium">Status</th>
                                        <th className="pb-2 text-right font-medium">Action</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-neutral-200/70 dark:divide-neutral-800">
                                    {tokens.map((t) => (
                                        <tr key={t.id}>
                                            <td className="py-3 font-medium">{t.name}</td>
                                            <td className="py-3 font-mono text-neutral-500">
                                                {t.token_prefix}…
                                            </td>
                                            <td className="py-3 text-neutral-500">
                                                {t.workspace_name || 'All workspaces'}
                                            </td>
                                            <td className="py-3">
                                                <div className="flex flex-wrap gap-1">
                                                    {(t.scopes ?? []).map((s) => (
                                                        <span
                                                            key={s}
                                                            className="rounded bg-neutral-100 px-1.5 py-0.5 font-mono text-[10px] dark:bg-neutral-800"
                                                        >
                                                            {s}
                                                        </span>
                                                    ))}
                                                </div>
                                            </td>
                                            <td className="py-3">
                                                {t.revoked_at ? (
                                                    <span className="rounded-full bg-red-50 px-2 py-0.5 text-[10px] font-medium text-red-700 dark:bg-red-950/60 dark:text-red-300">
                                                        Revoked
                                                    </span>
                                                ) : (
                                                    <span className="rounded-full bg-emerald-50 px-2 py-0.5 text-[10px] font-medium text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
                                                        Active
                                                    </span>
                                                )}
                                            </td>
                                            <td className="py-3 text-right">
                                                {!t.revoked_at && (
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            router.delete(`/settings/integrations/tokens/${t.id}`)
                                                        }
                                                        className="rounded px-2 py-1 text-red-600 hover:bg-red-50 dark:hover:bg-red-950"
                                                    >
                                                        Revoke
                                                    </button>
                                                )}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>

                {/* Audit Logs */}
                <section className="mt-6 rounded-xl border border-neutral-200 p-6 dark:border-neutral-800">
                    <h2 className="text-base font-semibold">Recent MCP Audit Log</h2>
                    {auditLogs.length === 0 ? (
                        <p className="mt-3 text-sm text-neutral-500">
                            No MCP tool or resource invocations recorded yet.
                        </p>
                    ) : (
                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="border-b border-neutral-200 text-neutral-500 dark:border-neutral-800">
                                    <tr>
                                        <th className="pb-2 font-medium">Method</th>
                                        <th className="pb-2 font-medium">Tool / Resource</th>
                                        <th className="pb-2 font-medium">Status</th>
                                        <th className="pb-2 font-medium">IP</th>
                                        <th className="pb-2 text-right font-medium">Time</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-neutral-200/70 dark:divide-neutral-800">
                                    {auditLogs.map((log) => (
                                        <tr key={log.id}>
                                            <td className="py-2 font-mono">{log.method}</td>
                                            <td className="py-2 font-mono text-neutral-600 dark:text-neutral-300">
                                                {log.tool_name || '—'}
                                            </td>
                                            <td className="py-2">
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-medium ${
                                                        log.status === 'ok'
                                                            ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                                                            : 'bg-red-50 text-red-700 dark:bg-red-950/60 dark:text-red-300'
                                                    }`}
                                                >
                                                    {log.status}
                                                </span>
                                            </td>
                                            <td className="py-2 font-mono text-neutral-500">
                                                {log.ip_address || '—'}
                                            </td>
                                            <td className="py-2 text-right text-neutral-500">
                                                {new Date(log.created_at).toLocaleString()}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>
            </div>
        </AppShell>
    );
}
