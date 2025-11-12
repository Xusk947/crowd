'use client';

import { SessionProvider } from 'next-auth/react';
import { SolanaProvider } from './SolanaProvider';
import { SolanaWalletProvider } from './SolanaWalletProvider';

export function Providers({ children }: { children: React.ReactNode }) {
  return (
    <SessionProvider>
      <SolanaWalletProvider>
        <SolanaProvider>
          {children}
        </SolanaProvider>
      </SolanaWalletProvider>
    </SessionProvider>
  );
}
