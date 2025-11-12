export interface ApiResponse<T> { 
    data: T;
    error: string | null;
    error_message: string | null;
}

export type NetworkType = 'mainnet' | 'devnet' | 'testnet';

export interface NonceResponse {
    nonce: string;
    message: string;
    expiresAt: string;
}

export interface LoginWithSolanaWalletRequest {
    wallet_address: string;
    network: NetworkType;
    signature: string;
    nonce: string;
}

export interface LoginWithSolanaWalletResponse {
    access_token: string;
    refresh_token: string;
    network: NetworkType;
}

export interface WalletData {
    address: string;
    network: NetworkType;
    accessToken: string;
    refreshToken: string;
}

export const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';
