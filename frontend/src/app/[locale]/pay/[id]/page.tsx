'use client';

import { useState, useEffect } from 'react';
import { useParams } from 'next/navigation';
import { PaymentTrigger } from './_components/payment-trigger';
import { fetchPaymentInfo } from './_actions/get-payment-info';
import { Card, CardContent } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, XCircle } from 'lucide-react';
import type { PaymentRequestResponse } from '@/app/_api/payment';

export default function PayPage() {
  const params = useParams();
  const id = params.id as string;
  
  const [paymentInfo, setPaymentInfo] = useState<PaymentRequestResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isPaymentRequest, setIsPaymentRequest] = useState(false);

  useEffect(() => {
    const loadPaymentInfo = async () => {
      try {
        setLoading(true);
        
        console.log('[PayPage] Loading payment info for ID:', id);
        const result = await fetchPaymentInfo(id);
        console.log('[PayPage] fetchPaymentInfo result:', result);
        
        if (result.error) {
          console.error('[PayPage] Error from fetchPaymentInfo:', result.error_message);
          setError(result.error_message || 'Failed to load payment information');
        } else if (result.data) {
          console.log('[PayPage] Payment info loaded successfully:', result.data);
          setPaymentInfo(result.data);
          setIsPaymentRequest(true);
        } else {
          console.warn('[PayPage] No data and no error in result');
          setError('No payment information returned');
        }
      } catch (err) {
        console.error('[PayPage] Exception in loadPaymentInfo:', err);
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    if (id) {
      loadPaymentInfo();
    }
  }, [id]);

  if (loading) {
    return (
      <div className="container mx-auto py-8 max-w-2xl">
        <Card>
          <CardContent className="flex items-center justify-center py-12">
            <Loader2 className="h-8 w-8 animate-spin" />
          </CardContent>
        </Card>
      </div>
    );
  }

  if (error || !paymentInfo) {
    return (
      <div className="container mx-auto py-8 max-w-2xl">
        <Alert variant="destructive">
          <XCircle className="h-4 w-4" />
          <AlertDescription>
            {error || 'Payment information not found'}
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  return (
    <div className="container mx-auto py-8 max-w-2xl">
      <PaymentTrigger 
        paymentInfo={paymentInfo} 
        paymentRequestId={isPaymentRequest ? id : undefined}
      />
    </div>
  );
}
