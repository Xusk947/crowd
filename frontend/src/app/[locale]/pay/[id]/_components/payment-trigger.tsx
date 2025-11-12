'use client';

import { useState } from 'react';
import { useWallet } from '@solana/wallet-adapter-react';
import { WalletMultiButton } from '@solana/wallet-adapter-react-ui';
import { Connection, PublicKey, Transaction, SystemProgram, LAMPORTS_PER_SOL } from '@solana/web3.js';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, CheckCircle2, XCircle, Wallet, ArrowRight, Coins } from 'lucide-react';
import type { PaymentRequestResponse } from '@/app/_api/payment';

type PaymentTriggerProps = {
  paymentInfo: PaymentRequestResponse;
  paymentRequestId?: string;
  onPaymentComplete?: (signature: string) => void;
};

export function PaymentTrigger({ paymentInfo, paymentRequestId, onPaymentComplete }: PaymentTriggerProps) {
  const wallet = useWallet();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [txSignature, setTxSignature] = useState<string | null>(null);
  const [webhookStatus, setWebhookStatus] = useState<'pending' | 'success' | 'error' | null>(null);

  const handlePayment = async () => {
    if (!wallet.connected || !wallet.publicKey || !wallet.sendTransaction) {
      setError('Wallet not connected');
      return;
    }

    setLoading(true);
    setError(null);
    setTxSignature(null);

    try {
      const rpcUrl = paymentInfo.network === 'mainnet'
        ? 'https://api.mainnet-beta.solana.com'
        : `https://api.${paymentInfo.network}.solana.com`;
      
      const connection = new Connection(rpcUrl, 'finalized');

      if (!paymentInfo.recipient_wallet || paymentInfo.recipient_wallet.trim().length === 0) {
        throw new Error('Invalid recipient wallet address: empty');
      }
      
      const base58Regex = /^[1-9A-HJ-NP-Za-km-z]+$/;
      if (!base58Regex.test(paymentInfo.recipient_wallet)) {
        throw new Error('Recipient wallet address contains invalid characters');
      }
      
      const recipientPubkey = new PublicKey(paymentInfo.recipient_wallet);

      const lamports = parseInt(paymentInfo.required_amount);

      const transaction = new Transaction().add(
        SystemProgram.transfer({
          fromPubkey: wallet.publicKey,
          toPubkey: recipientPubkey,
          lamports,
        })
      );

      const signature = await wallet.sendTransaction(transaction, connection);

      await connection.confirmTransaction(signature, 'finalized');

      setTxSignature(signature);
      
      if (paymentRequestId) {
        try {
          setWebhookStatus('pending');
          const backendUrl = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8000';
          const webhookUrl = `${backendUrl}/discovery/webhook/payment`;
          const webhookPayload = {
            session_id: paymentRequestId,
            signature: signature,
            account: wallet.publicKey.toString(),
          };

          console.log('[PaymentTrigger] Calling webhook:', webhookUrl);
          console.log('[PaymentTrigger] Webhook payload:', webhookPayload);

          const response = await fetch(webhookUrl, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(webhookPayload),
          });

          console.log('[PaymentTrigger] Webhook response status:', response.status);

          if (!response.ok) {
            setWebhookStatus('error');
            const errorText = await response.text();
            console.error('[PaymentTrigger] Webhook error response:', errorText);
            try {
              const errorData = JSON.parse(errorText);
              console.error('[PaymentTrigger] Parsed error:', errorData);
            } catch {
              console.error('[PaymentTrigger] Raw error:', errorText);
            }
          } else {
            setWebhookStatus('success');
            const successData = await response.json();
            console.log('[PaymentTrigger] Webhook success:', successData);
          }
        } catch (err) {
          setWebhookStatus('error');
          console.error('[PaymentTrigger] Failed to notify backend:', err);
        }
      } else {
        console.warn('[PaymentTrigger] No paymentRequestId, skipping webhook');
      }
      
      if (onPaymentComplete) {
        onPaymentComplete(signature);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Payment failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Payment Required</CardTitle>
          <CardDescription>
            Complete the payment to proceed
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-3">
            <div className="flex items-center justify-between p-4 border rounded-lg">
              <div className="flex items-center gap-3">
                <Wallet className="h-5 w-5" />
                <div>
                  <p className="font-medium">Wallet Status</p>
                  <p className="text-sm text-muted-foreground">
                    {wallet.connected
                      ? wallet.publicKey?.toString().slice(0, 8) + '...'
                      : 'Not connected'}
                  </p>
                </div>
              </div>
              <WalletMultiButton />
            </div>
          </div>

          <div className="p-4 bg-muted rounded-lg space-y-2">
            <p className="text-sm">
              <span className="font-medium">Amount:</span> {(parseInt(paymentInfo.required_amount) / LAMPORTS_PER_SOL).toFixed(4)} SOL
            </p>
            <p className="text-sm">
              <span className="font-medium">Recipient:</span>{' '}
              {paymentInfo.recipient_wallet.slice(0, 8)}...{paymentInfo.recipient_wallet.slice(-8)}
            </p>
            <p className="text-sm">
              <span className="font-medium">Network:</span> {paymentInfo.network}
            </p>
            <p className="text-sm">
              <span className="font-medium">Status:</span> {paymentInfo.status}
            </p>
            <p className="text-sm">
              <span className="font-medium">Expires:</span>{' '}
              {new Date(paymentInfo.expires_at).toLocaleString()}
            </p>
          </div>

          <Button
            onClick={handlePayment}
            disabled={loading || !wallet.connected || !!txSignature}
            className="w-full"
            size="lg"
          >
            {loading ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                Processing...
              </>
            ) : txSignature ? (
              <>
                <CheckCircle2 className="mr-2 h-4 w-4" />
                Payment Completed
              </>
            ) : (
              <>
                <Coins className="mr-2 h-4 w-4" />
                Pay {(parseInt(paymentInfo.required_amount) / LAMPORTS_PER_SOL).toFixed(4)} SOL
                <ArrowRight className="ml-2 h-4 w-4" />
              </>
            )}
          </Button>

          {txSignature && (
            <>
              <Alert>
                <CheckCircle2 className="h-4 w-4" />
                <AlertDescription>
                  <p className="font-semibold">Payment Successful!</p>
                  <p className="text-xs mt-1 break-all">Signature: {txSignature}</p>
                  <a
                    href={`https://explorer.solana.com/tx/${txSignature}?cluster=${paymentInfo.network}`}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-xs text-blue-600 hover:underline mt-2 block"
                  >
                    View on Solana Explorer
                  </a>
                </AlertDescription>
              </Alert>
              
              {webhookStatus === 'pending' && (
                <Alert>
                  <Loader2 className="h-4 w-4 animate-spin" />
                  <AlertDescription>
                    <p className="font-semibold">Notifying backend...</p>
                  </AlertDescription>
                </Alert>
              )}
              
              {webhookStatus === 'success' && (
                <Alert>
                  <CheckCircle2 className="h-4 w-4" />
                  <AlertDescription>
                    <p className="font-semibold">Backend notified successfully!</p>
                    <p className="text-xs mt-1">Payment session updated</p>
                  </AlertDescription>
                </Alert>
              )}
              
              {webhookStatus === 'error' && (
                <Alert variant="destructive">
                  <XCircle className="h-4 w-4" />
                  <AlertDescription>
                    <p className="font-semibold">Failed to notify backend</p>
                    <p className="text-xs mt-1">Check console for details</p>
                  </AlertDescription>
                </Alert>
              )}
            </>
          )}

          {error && (
            <Alert variant="destructive">
              <XCircle className="h-4 w-4" />
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>How It Works</CardTitle>
        </CardHeader>
        <CardContent>
          <ol className="list-decimal list-inside space-y-2 text-sm">
            <li>Connect your Solana wallet (Phantom, Solflare, etc.)</li>
            <li>Review the payment details above</li>
            <li>Click &quot;Pay&quot; to create a Solana transaction</li>
            <li>Confirm the payment in your wallet</li>
            <li>Wait for transaction confirmation</li>
          </ol>
        </CardContent>
      </Card>
    </div>
  );
}
