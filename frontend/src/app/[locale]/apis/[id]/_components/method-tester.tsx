'use client';

import { useState } from 'react';
import { useWallet } from '@solana/wallet-adapter-react';
import { useSession } from 'next-auth/react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Loader2, CheckCircle2, XCircle, Play, Coins } from 'lucide-react';
import { executeAPIMethod, waitForPayment } from '@/app/_api/payment';

type MethodParameter = {
  id: string;
  name: string;
  in: string;
  type: string;
  required: boolean;
  description: string;
};

type ApiMethod = {
  id: string;
  summary: string;
  description: string;
  endpoint: string;
  http_method: string;
  call_price: string;
  parameters: MethodParameter[];
  payment_info?: {
    recipient_wallet: string;
    network: string;
  };
};

type MethodTesterProps = {
  method: ApiMethod;
  ownerWalletId: string;
};

type APIResponse = {
  status_code: number;
  data: unknown;
};

export function MethodTester({ method }: MethodTesterProps) {
  const wallet = useWallet();
  const { status } = useSession();
  const [loading, setLoading] = useState(false);
  const [parameters, setParameters] = useState<Record<string, string>>({});
  const [result, setResult] = useState<APIResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [txSignature, setTxSignature] = useState<string | null>(null);
  const [paymentUrl, setPaymentUrl] = useState<string | null>(null);
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [expanded, setExpanded] = useState(false);

  const priceInSOL = parseFloat(method.call_price);
  const isFree = priceInSOL === 0 || isNaN(priceInSOL);


  const handleExecuteCall = async (sessionId: string) => {
    try {
      console.log('[handleExecuteCall] Waiting for payment...', sessionId);

      const response = await waitForPayment(sessionId);

      console.log('[handleExecuteCall] Wait response:', response);

      if (response.error) {
        setError(response.error_message || 'Failed to wait for payment');
        return;
      }

      if (response.data?.status === 'success' && response.data.api_response) {
        const apiResponse = response.data.api_response;
        const formattedResult: APIResponse = {
          status_code: apiResponse.status_code || 200,
          data: apiResponse
        };

        setResult(formattedResult);
        console.log('=== PAYMENT CONFIRMED & API EXECUTED ===');
      } else if (response.data?.status === 'timeout') {
        setError('Payment timeout - please try again');
      } else {
        setError('Unexpected response from wait endpoint');
      }
    } catch (err) {
      console.error('[handleExecuteCall] Error:', err);
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  };

  const handleFreeCall = async () => {
    console.log('=== API CALL START ===');
    console.log('[handleFreeCall] Method ID:', method.id);
    console.log('[handleFreeCall] Parameters:', parameters);

    setLoading(true);
    setError(null);
    setResult(null);

    try {
      const response = await executeAPIMethod(method.id, { parameters });

      console.log('[handleFreeCall] Raw response:', response);
      console.log('[handleFreeCall] Response.error:', response.error);
      console.log('[handleFreeCall] Response.data:', response.data);

      if (response.error) {
        console.error('[handleFreeCall] Error in response');
        setError(response.error_message || 'Failed to execute API');
        setLoading(false);
        return;
      }

      if (response.data?.status === 'success' && response.data.api_response) {
        console.log('[handleFreeCall] Setting result:', response.data.api_response);

        const apiResponse = response.data.api_response;
        const formattedResult: APIResponse = {
          status_code: apiResponse.status_code || 200,
          data: apiResponse
        };

        setResult(formattedResult);
        setLoading(false);
        console.log('=== API CALL SUCCESS ===');
        console.log('[handleFreeCall] Result set, loading:', false);
      } else {
        console.error('[handleFreeCall] Unexpected response format:', response.data);
        setError('Unexpected response format');
        setLoading(false);
      }
    } catch (err) {
      console.error('=== API CALL ERROR ===', err);
      setError(err instanceof Error ? err.message : 'Unknown error');
      setLoading(false);
    }
  };

  const handlePayAndExecute = async () => {
    if (isFree) {
      await handleFreeCall();
      return;
    }

    setLoading(true);
    setError(null);
    setResult(null);
    setPaymentUrl(null);
    setSessionId(null);

    try {
      console.log('[handlePayAndExecute] Executing paid API method...');

      const executeResponse = await executeAPIMethod(method.id, { parameters });

      console.log('[handlePayAndExecute] Execute response:', executeResponse);

      if (executeResponse.error) {
        setError(executeResponse.error_message || 'Failed to execute API');
        setLoading(false);
        return;
      }

      if (executeResponse.data?.status === 'payment_required') {
        const { session_id, payment_url } = executeResponse.data;

        if (!session_id || !payment_url) {
          setError('Invalid payment response');
          setLoading(false);
          return;
        }

        setSessionId(session_id);
        setPaymentUrl(payment_url);

        console.log('[handlePayAndExecute] Payment required. Opening payment page...');
        window.open(payment_url, '_blank');

        console.log('[handlePayAndExecute] Waiting for payment...');
        await handleExecuteCall(session_id);

      } else if (executeResponse.data?.status === 'success' && executeResponse.data.api_response) {
        const apiResponse = executeResponse.data.api_response;
        const formattedResult: APIResponse = {
          status_code: apiResponse.status_code || 200,
          data: apiResponse
        };

        setResult(formattedResult);
        setLoading(false);
        console.log('=== API EXECUTED SUCCESSFULLY (FREE) ===');
      } else {
        setError('Unexpected response format');
        setLoading(false);
      }
    } catch (err) {
      console.error('[handlePayAndExecute] Error:', err);
      setError(err instanceof Error ? err.message : 'Unknown error');
      setLoading(false);
    }
  };

  return (
    <Card className="border-l-4 border-l-primary">
      <CardHeader className="cursor-pointer" onClick={() => setExpanded(!expanded)}>
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <div className="flex items-center gap-3 mb-2">
              <Badge variant="outline" className="font-mono">
                {method.http_method}
              </Badge>
              <code className="text-sm">{method.endpoint}</code>
            </div>
            <CardTitle className="text-lg">{method.summary}</CardTitle>
            {method.description && (
              <CardDescription className="mt-1">{method.description}</CardDescription>
            )}
          </div>
          <div className="flex items-center gap-2 ml-4">
            {isFree ? (
              <Badge variant="default" className="bg-green-500 hover:bg-green-600 text-white">
                FREE
              </Badge>
            ) : (
              <Badge variant="secondary" className="flex items-center gap-1">
                <Coins className="h-3 w-3" />
                {priceInSOL.toFixed(4)} SOL
              </Badge>
            )}
            <Button
              size="sm"
              variant={expanded ? 'secondary' : 'default'}
              onClick={(e) => {
                e.stopPropagation();
                setExpanded(!expanded);
              }}
            >
              <Play className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </CardHeader>

      {expanded && (
        <CardContent className="space-y-4 border-t pt-4">
          {status !== 'authenticated' && (
            <Alert>
              <AlertDescription>
                <p className="text-sm">
                  Please connect your wallet to test this method
                </p>
              </AlertDescription>
            </Alert>
          )}

          {method.parameters && method.parameters.length > 0 && (
            <div className="space-y-3">
              <Label className="text-base font-semibold">Parameters</Label>
              {method.parameters.map((param) => (
                <div key={param.id} className="space-y-1">
                  <Label className="text-sm">
                    {param.name}
                    {param.required && <span className="text-red-500 ml-1">*</span>}
                    <span className="text-muted-foreground ml-2 font-normal">
                      ({param.type} - {param.in})
                    </span>
                  </Label>
                  <Input
                    placeholder={param.description}
                    value={parameters[param.name] || ''}
                    onChange={(e) =>
                      setParameters({ ...parameters, [param.name]: e.target.value })
                    }
                  />
                </div>
              ))}
            </div>
          )}

          <Button
            onClick={handlePayAndExecute}
            disabled={loading || (isFree ? status !== 'authenticated' : !wallet.connected || status !== 'authenticated')}
            className="w-full"
            size="lg"
            variant={isFree ? 'default' : 'default'}
          >
            {loading ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                {isFree ? 'Executing...' : 'Processing...'}
              </>
            ) : isFree ? (
              <>
                <Play className="mr-2 h-4 w-4" />
                Execute (Free)
              </>
            ) : (
              <>
                <Coins className="mr-2 h-4 w-4" />
                Pay {priceInSOL.toFixed(4)} SOL & Execute
              </>
            )}
          </Button>

          {txSignature && (
            <Alert>
              <CheckCircle2 className="h-4 w-4" />
              <AlertDescription>
                <p className="font-semibold">Payment Successful!</p>
                <p className="text-xs mt-1 break-all">Tx: {txSignature.slice(0, 16)}...</p>
              </AlertDescription>
            </Alert>
          )}

          {error && (
            <Alert variant="destructive">
              <XCircle className="h-4 w-4" />
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}

          {result && (
            <Alert>
              <CheckCircle2 className="h-4 w-4" />
              <AlertDescription>
                <div className="space-y-2">
                  <p className="font-semibold">API Response</p>
                  <p className="text-sm">
                    Status Code: {result.status_code}
                  </p>
                  <div className="mt-2">
                    <pre className="p-4 bg-muted rounded-lg overflow-x-auto text-xs max-h-96 whitespace-pre-wrap break-words">
                      {JSON.stringify(result.data, null, 2)}
                    </pre>
                  </div>
                </div>
              </AlertDescription>
            </Alert>
          )}

          {paymentUrl && (
            <Alert>
              <Coins className="h-4 w-4" />
              <AlertDescription>
                <p className="font-semibold">Payment Required</p>
                <p className="text-xs mt-1">Payment page opened in new tab</p>
                <a
                  href={paymentUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-xs text-blue-600 hover:underline mt-2 block"
                >
                  Open payment page again
                </a>
              </AlertDescription>
            </Alert>
          )}
        </CardContent>
      )}
    </Card>
  );
}
