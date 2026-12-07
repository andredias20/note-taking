export interface User {
    id: number;
    name: string;
    email: string;
}

export interface WorkspaceSummary {
    id: string;
    name: string;
    slug: string;
    icon: string;
    role: 'owner' | 'editor' | 'viewer';
}

export interface PageSummary {
    id: string;
    parent_id: string | null;
    title: string;
    icon: string | null;
    is_favorite: boolean;
    is_archived: boolean;
    position: number;
}

export interface PageDetail {
    id: string;
    workspace_id: string;
    parent_id: string | null;
    title: string;
    icon: string | null;
    cover_color: string | null;
    position: number;
    is_favorite: boolean;
    is_archived: boolean;
    updated_at: string;
}

export type BlockType =
    | 'paragraph'
    | 'heading_1'
    | 'heading_2'
    | 'heading_3'
    | 'bullet_list'
    | 'numbered_list'
    | 'todo'
    | 'quote'
    | 'callout'
    | 'code'
    | 'divider'
    | 'toggle';

export interface Block {
    id: string;
    page_id?: string;
    type: BlockType;
    content: string;
    properties: Record<string, unknown>;
    position: number;
}

export interface WorkspaceMember {
    id: number;
    user_id: number;
    name: string;
    email: string;
    role: 'owner' | 'editor' | 'viewer';
}

export interface IntegrationTokenView {
    id: string;
    name: string;
    token_prefix: string;
    workspace_id: string | null;
    workspace_name: string | null;
    scopes: string[];
    last_used_at: string | null;
    expires_at: string | null;
    revoked_at: string | null;
    created_at: string;
}

export interface McpAuditLog {
    id: string;
    method: string;
    tool_name: string | null;
    status: string;
    ip_address: string | null;
    created_at: string;
}

export interface SharedProps {
    [key: string]: unknown;
    appName: string;
    mcpEndpoint: string;
    auth: {
        user: User | null;
    };
    status?: string;
}
