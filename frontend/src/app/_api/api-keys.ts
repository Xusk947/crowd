'use server';

import { fetchWithAuth } from './apis';

export type ApiKey = {
    id: string;
    name: string;
    last_used: string | null;
    is_active: boolean;
    created_at: string;
    expires_at?: string | null;
};

export type CreateApiKeyRequest = {
    name: string;
    expires_at?: string;
};

export type CreateApiKeyResponse = {
    id: string;
    name: string;
    token: string;
    is_active: boolean;
    created_at: string;
    expires_at?: string | null;
};

export type ApiTokenLog = {
    id: string;
    endpoint: string;
    request_method: string;
    status_code: number;
    response_time_ms: number;
    created_at: string;
};

export async function getApiKeys() {
    return fetchWithAuth<ApiKey[]>('/apikeys', {
        method: 'GET',
    });
}

export async function createApiKey(request: CreateApiKeyRequest) {
    return fetchWithAuth<CreateApiKeyResponse>('/apikeys', {
        method: 'POST',
        body: JSON.stringify(request),
    });
}

export async function deleteApiKey(id: string) {
    return fetchWithAuth<void>(`/apikeys/${id}`, {
        method: 'DELETE',
    });
}

export async function getApiKeyLogs(id: string, limit = 50, offset = 0) {
    return fetchWithAuth<ApiTokenLog[]>(`/apikeys/${id}/logs?limit=${limit}&offset=${offset}`, {
        method: 'GET',
    });
}
