'use client';

import { useWallet } from '@solana/wallet-adapter-react';
import { useWalletModal } from '@solana/wallet-adapter-react-ui';
import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { Button } from '@/components/ui/button';
import bs58 from 'bs58';
import { Wallet, Loader2 } from 'lucide-react';
import { getAuthNonce } from '@/app/_api/apis';
import { useSession, signIn, signOut } from 'next-auth/react';
import { toast } from 'sonner';

export function WalletButton() {
  const { publicKey, signMessage, disconnect, connected } = useWallet();
  const { setVisible } = useWalletModal();
  const { data: session, status } = useSession();
  const [isAuthenticating, setIsAuthenticating] = useState(false);
  const t = useTranslations('Wallet');

  useEffect(() => {
    if (connected && publicKey && status === 'unauthenticated') {
      handleAuthentication();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [connected, publicKey, status]);

  const handleAuthentication = async () => {
    if (!publicKey || !signMessage) {
      return;
    }

    setIsAuthenticating(true);

    try {
      const nonceResult = await getAuthNonce();

      if (!nonceResult.data) {
        throw new Error('No data in response');
      }

      const { nonce, message } = nonceResult.data;

      const messageBytes = new TextEncoder().encode(message);
      const signature = await signMessage(messageBytes);
      const signatureBase58 = bs58.encode(signature);

      const result = await signIn('solana-wallet', {
        wallet_address: publicKey.toBase58(),
        signature: signatureBase58,
        nonce,
        network: 'devnet',
        redirect: false,
      });

      if (result?.error) {
        throw new Error(result.error);
      }
    } catch (err) {
      console.error('Authentication error:', err);
      toast.error(err instanceof Error ? err.message : 'Authentication failed');
      await disconnect();
    } finally {
      setIsAuthenticating(false);
    }
  };

  const handleDisconnect = async () => {
    try {
      await signOut({ redirect: false });
      await disconnect();
    } catch (err) {
      console.error('Disconnect error:', err);
    }
  };

  if (isAuthenticating) {
    return (
      <Button disabled className="gap-2">
        <Loader2 className="h-4 w-4 animate-spin" />
        {t('authenticating')}
      </Button>
    );
  }

  if (publicKey && session) {
    return (
      <Button onClick={handleDisconnect} variant="outline" className="gap-2">
        <Wallet className="h-4 w-4" />
        {publicKey.toBase58().slice(0, 4)}...{publicKey.toBase58().slice(-4)}
      </Button>
    );
  }

  return (
    <Button onClick={() => setVisible(true)} className="gap-2">
      <Wallet className="h-4 w-4" />
      {t('selectWallet')}
    </Button>
  );
}
