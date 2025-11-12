'use server';

import { cookies } from "next/headers";
import { API_BASE_URL } from "./types";
import { auth } from "@/app/api/auth/[...nextauth]/route";

type NetworkType = 'mainnet' | 'devnet' | 'testnet';

type APIResponse<T> = {
    data?: T;
    error: boolean;
    error_message?: string;
};

export type MethodParameter = {
    name: string;
    type: string;
    in: string;
    required: boolean;
    description?: string;
};

export type MethodResponse = {
    description: string;
};

export type APIMethod = {
    method: string;
    endpoint: string;
    summary: string;
    description?: string;
    call_price?: string;
    parameters?: MethodParameter[];
    responses?: Record<string, MethodResponse>;
    tags?: string[];
};

export type CreateAPIRequest = {
    name: string;
    base_url: string;
    description: string;
    documentation_url: string;
    tags: string[];
    auth_type?: string;
    auth_value?: string;
    auth_header_name?: string;
    methods?: APIMethod[];
};

export type UpdateAPIRequest = {
    name?: string;
    base_url?: string;
    description?: string;
    documentation_url?: string;
    tags?: string[];
    auth_type?: string;
    auth_value?: string;
    auth_header_name?: string;
    methods?: APIMethod[];
};

export type APIMethodDetail = {
    id: string;
    summary: string;
    description: string;
    endpoint: string;
    http_method: string;
    call_price: string;
    parameters: Array<{
        id: string;
        name: string;
        in: string;
        type: string;
        required: boolean;
        description: string;
    }>;
    payment_info?: {
        recipient_wallet: string;
        network: string;
    };
};

export type API = {
    id: string;
    name: string;
    base_url: string;
    description: string;
    documentation_url: string;
    owner_wallet_id: string;
    is_real_owner: boolean;
    tags: string[];
    auth_type?: string;
    auth_value?: string;
    auth_header_name?: string;
    created_at: string;
    updated_at: string;
    methods?: APIMethodDetail[];
};

function convertLamportsToSOL<T>(obj: T): T {
    if (obj === null || obj === undefined) return obj;
    
    if (Array.isArray(obj)) {
        return obj.map(item => convertLamportsToSOL(item)) as T;
    }
    
    if (typeof obj === 'object') {
        const converted: Record<string, unknown> = {};
        for (const key in obj) {
            if (key === 'call_price') {
                const value = obj[key];
                if (typeof value === 'string' || typeof value === 'number') {
                    const lamports = typeof value === 'string' ? parseInt(value, 10) : value;
                    if (!isNaN(lamports)) {
                        converted[key] = (lamports / 1_000_000_000).toFixed(9);
                    } else {
                        converted[key] = value;
                    }
                } else {
                    converted[key] = value;
                }
            } else {
                converted[key] = convertLamportsToSOL(obj[key]);
            }
        }
        return converted as T;
    }
    
    return obj;
}

function convertSOLToLamports<T>(obj: T): T {
    if (obj === null || obj === undefined) return obj;
    
    if (Array.isArray(obj)) {
        return obj.map(item => convertSOLToLamports(item)) as T;
    }
    
    if (typeof obj === 'object') {
        const converted: Record<string, unknown> = {};
        for (const key in obj) {
            if (key === 'call_price') {
                const value = obj[key];
                if (typeof value === 'string' || typeof value === 'number') {
                    const sol = typeof value === 'string' ? parseFloat(value) : value;
                    if (!isNaN(sol)) {
                        converted[key] = Math.round(sol * 1_000_000_000).toString();
                    } else {
                        converted[key] = value;
                    }
                } else {
                    converted[key] = value;
                }
            } else {
                converted[key] = convertSOLToLamports(obj[key]);
            }
        }
        return converted as T;
    }
    
    return obj;
}

export async function fetchWithoutAuth<T>(
    endpoint: string,
    options: RequestInit = {}
): Promise<APIResponse<T>> {
    try {
        const headers = new Headers(options?.headers);
        const session = await auth()
        if (session?.access_token) {
            headers.set('Authorization', `Bearer ${session.access_token}`);
        }

        headers.set('Content-Type', 'application/json');
        options.headers = headers;


        const response = await fetch(`${API_BASE_URL}${endpoint}`, options);

        if (!response.ok) {
            throw new Error(response.statusText);
        }

        if (response.status === 204) {
            return { error: false } as APIResponse<T>;
        }

        const data = await response.json();

        if (data.error) {
            throw new Error(data.error_message || 'API returned an error');
        }

        const convertedData = convertLamportsToSOL(data);

        return convertedData;
    } catch (error) {
        return {
            error: true,
            error_message: error instanceof Error ? error.message : 'Network error',
        };
    }
}

export async function fetchWithAuth<T>(
    endpoint: string,
    options: RequestInit = {}
): Promise<APIResponse<T>> {
    const session = await auth()

    const headers = new Headers(options.headers);
    if (session?.access_token) {
        headers.set('Authorization', `Bearer ${session.access_token}`);
    }
    headers.set('Content-Type', 'application/json');

    const url = `${API_BASE_URL}${endpoint}`;
    console.debug('[fetchWithAuth] Request:', { url, method: options.method || 'GET' });

    try {
        const response = await fetch(url, {
            ...options,
            headers,
        });

        console.debug('[fetchWithAuth] Response status:', response.status, response.statusText);

        if (!response.ok) {
            const errorText = await response.text();
            console.debug('[fetchWithAuth] Error response:', errorText);
            throw new Error(response.statusText);
        }

        if (response.status === 204) {
            return { error: false } as APIResponse<T>;
        }

        const rawData = await response.text();
        console.debug('[fetchWithAuth] Raw response:', rawData);
        
        const data = JSON.parse(rawData);
        console.debug('[fetchWithAuth] Parsed data:', data);
        
        if (data.error) {
            throw new Error(data.error_message || 'API returned an error');
        }

        const convertedData = convertLamportsToSOL(data);
        console.debug('[fetchWithAuth] Converted data:', convertedData);

        return convertedData
    } catch (error) {
        console.error('[fetchWithAuth] Exception:', error);
        return {
            error: true,
            error_message: error instanceof Error ? error.message : 'Network error',
        };
    }
}

export async function createAPI(apiData: CreateAPIRequest) {
    const convertedData = convertSOLToLamports(apiData);
    return fetchWithAuth<API>('/core/apis', {
        method: 'POST',
        body: JSON.stringify(convertedData),
    });
}

export async function getMyAPIs() {
    return fetchWithAuth<API[]>('/core/apis/my');
}

export async function getAPIById(id: string) {
    return fetchWithoutAuth<API>(`/core/apis/${id}`);
}

export async function updateAPI(id: string, updateData: UpdateAPIRequest) {
    const convertedData = convertSOLToLamports(updateData);
    return fetchWithAuth<API>(`/core/apis/${id}`, {
        method: 'PUT',
        body: JSON.stringify(convertedData),
    });
}

export async function deleteAPI(id: string) {
    const d = await fetchWithAuth<void>(`/core/apis/${id}`, {
        method: 'DELETE',
    });

    const data = d
    console.log(data)

    return data
}

export async function getAPIs(offset: number = 0, limit: number = 10, query?: string) {
    const params = new URLSearchParams({
        offset: offset.toString(),
        limit: limit.toString(),
    });
    
    if (query && query.trim()) {
        params.append('query', query.trim());
    }
    
    return fetchWithoutAuth<API[]>(`/core/apis?${params.toString()}`, {
        method: 'GET',
    });
}

export async function checkApiOwnership(id: string) {
    return fetchWithAuth<{ is_owner: boolean }>(`/core/apis/${id}/check-ownership`, {
        method: 'GET',
    });
}

export async function loginWithWallet(walletData: {
    wallet_address: string;
    network: NetworkType;
    nonce: string;
    signature: string;
}) {
    console.log(walletData)
    return fetchWithoutAuth<{
        access_token: string;
        refresh_token: string;
        network: NetworkType;
    }>('/auth/login/wallet', {
        method: 'POST',
        body: JSON.stringify(walletData),
    });
}

export async function getAuthNonce() {
    return fetchWithoutAuth<{ nonce: string; message: string }>('/auth/nonce');
}

export async function logout(refreshToken?: string) {
    return fetchWithAuth<{ message: string }>('/auth/logout', {
        method: 'POST',
        body: refreshToken ? JSON.stringify({ refresh_token: refreshToken }) : undefined,
    });
}

export async function clearCookies() {
    const cookieStore = await cookies();
    cookieStore.delete('access_token')
    cookieStore.delete('refresh_token')
}

