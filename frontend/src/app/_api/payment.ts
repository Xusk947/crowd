'use server';

import { API_BASE_URL } from './types';
import { fetchWithAuth, fetchWithoutAuth } from './apis';

export type ExecuteAPIRequest = {
    parameters?: Record<string, string>;
    headers?: Record<string, string>;
    body?: string;
};

export type ExecuteAPIResponse = {
    status: 'success' | 'payment_required';
    message?: string;
    session_id?: string;
    payment_url?: string;
    amount_sol?: number;
    amount_lamports?: string;
    network?: string;
    recipient?: string;
    api_response?: {
        status_code: number;
        data: unknown;
    };
};

export type WaitForPaymentResponse = {
    status: 'success' | 'timeout' | 'error';
    message: string;
    session_id?: string;
    api_response?: {
        status_code: number;
        data: unknown;
    };
};

export type SolanaPayTransactionResponse = {
    transaction: string;
    message: string;
    label: string;
    links?: {
        next?: {
            type: string;
            href: string;
        };
    };
};

export type PaymentRequestResponse = {
    request_id: string;
    status: string;
    method_id: string;
    required_amount: string;
    recipient_wallet: string;
    network: string;
    expires_at: string;
    created_at: string;
};

export async function executeAPIMethod(methodId: string, request: ExecuteAPIRequest = {}) {
    console.log('[executeAPIMethod] Calling:', methodId);
    console.log('[executeAPIMethod] Request:', request);
    
    const result = await fetchWithoutAuth<ExecuteAPIResponse>(`/discovery/execute/${methodId}`, {
        method: 'POST',
        body: JSON.stringify(request),
    });
    
    console.log('[executeAPIMethod] Result:', result);
    return result;
}

export async function waitForPayment(sessionId: string) {
    return fetchWithoutAuth<WaitForPaymentResponse>(`/discovery/execute/wait/${sessionId}`, {
        method: 'GET',
    });
}

export async function getPaymentInfo(sessionId: string): Promise<{
    error: boolean;
    data?: PaymentRequestResponse;
    error_message?: string;
}> {
    try {
        console.log('[getPaymentInfo] Fetching from:', `${API_BASE_URL}/discovery/pay/${sessionId}`);
        
        const response = await fetch(`${API_BASE_URL}/discovery/pay/${sessionId}`, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json',
            },
        });

        console.log('[getPaymentInfo] Response status:', response.status);

        if (!response.ok) {
            const errorText = await response.text();
            console.error('[getPaymentInfo] Error response:', errorText);
            return {
                error: true,
                error_message: `HTTP ${response.status}: ${response.statusText}`,
            };
        }

        const rawData = await response.text();
        console.log('[getPaymentInfo] Raw response:', rawData);
        
        const data = JSON.parse(rawData) as SolanaPayTransactionResponse;
        console.log('[getPaymentInfo] Parsed Solana Pay response:', data);

        const decoded = JSON.parse(
            Buffer.from(data.transaction, 'base64').toString('utf-8')
        ) as { amount: string; memo: string; recipient: string; type: string };
        
        console.log('[getPaymentInfo] Decoded transaction:', decoded);

        const paymentInfo: PaymentRequestResponse = {
            request_id: decoded.memo,
            status: 'pending',
            method_id: '',
            required_amount: decoded.amount,
            recipient_wallet: decoded.recipient,
            network: 'devnet',
            expires_at: new Date(Date.now() + 30 * 60 * 1000).toISOString(),
            created_at: new Date().toISOString(),
        };

        return {
            error: false,
            data: paymentInfo,
        };
    } catch (error) {
        console.error('[getPaymentInfo] Exception:', error);
        return {
            error: true,
            error_message: error instanceof Error ? error.message : 'Failed to fetch payment information',
        };
    }
}
