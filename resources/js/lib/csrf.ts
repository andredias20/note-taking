export function getXsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export async function appFetch<T = unknown>(url: string, init: RequestInit = {}): Promise<T> {
    const headers = new Headers(init.headers ?? {});
    headers.set('Accept', 'application/json');
    if (init.body && !headers.has('Content-Type')) {
        headers.set('Content-Type', 'application/json');
    }
    const token = getXsrfToken();
    if (token) {
        headers.set('X-XSRF-TOKEN', token);
    }

    const res = await fetch(url, {
        ...init,
        headers,
        credentials: 'same-origin',
    });

    if (!res.ok) {
        const text = await res.text();
        throw new Error(text || `Request failed (${res.status})`);
    }

    if (res.status === 204) {
        return undefined as T;
    }

    return (await res.json()) as T;
}
