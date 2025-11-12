'use client';

import { createX402Client } from 'x402-solana/client';
import type { WalletContextState } from '@solana/wallet-adapter-react';

export type X402ClientConfig = {
  wallet: WalletContextState;
  network?: 'solana-devnet' | 'solana';
  maxPaymentAmount?: bigint;
};

export function createSolanaX402Client(config: X402ClientConfig) {
  const { wallet, network = 'solana-devnet', maxPaymentAmount } = config;

  if (!wallet.connected || !wallet.publicKey) {
    throw new Error('Wallet not connected');
  }

  if (!wallet.signTransaction) {
    throw new Error('Wallet does not support transaction signing');
  }

  const signTransaction = wallet.signTransaction;

  return createX402Client({
    wallet: {
      address: wallet.publicKey.toString(),
      signTransaction: async (tx) => {
        const signedTx = await signTransaction(tx);
        return signedTx;
      },
    },
    network,
    maxPaymentAmount: maxPaymentAmount || BigInt(10_000_000),
  });
}

export async function fetchWithX402Payment<T = unknown>(
  url: string,
  wallet: WalletContextState,
  options?: RequestInit & {
    network?: 'solana-devnet' | 'solana';
    maxPaymentAmount?: bigint;
  }
): Promise<T> {
  const client = createSolanaX402Client({
    wallet,
    network: options?.network,
    maxPaymentAmount: options?.maxPaymentAmount,
  });

  const response = await client.fetch(url, {
    method: options?.method || 'GET',
    headers: options?.headers,
    body: options?.body,
  });

  if (!response.ok) {
    throw new Error(`Request failed: ${response.statusText}`);
  }

  return response.json();
}
