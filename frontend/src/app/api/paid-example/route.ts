import { NextRequest, NextResponse } from 'next/server';
import { createX402Handler, verifyAndProcessPayment } from '@/lib/x402-server';

const x402Handler = createX402Handler({
  network: 'solana-devnet',
});

export async function POST(req: NextRequest) {
  const baseUrl = process.env.NEXT_PUBLIC_BASE_URL || 'http://localhost:3000';
  
  const paymentResult = await verifyAndProcessPayment(
    x402Handler,
    req,
    {
      amount: '100000',
      description: 'Premium API Call',
      resource: `${baseUrl}/api/paid-example`,
      network: 'solana-devnet',
    }
  );

  if (!paymentResult.success) {
    if ('response' in paymentResult && paymentResult.response) {
      return NextResponse.json(paymentResult.response.body, {
        status: paymentResult.response.status,
      });
    }
    return NextResponse.json(
      { error: 'error' in paymentResult ? paymentResult.error : 'Payment required' },
      { status: 402 }
    );
  }

  const result = {
    message: 'Payment verified! Here is your premium data.',
    data: {
      secret: 'This is premium content only available after payment',
      timestamp: new Date().toISOString(),
      premium: true,
    },
  };

  return NextResponse.json(result);
}

export async function GET(req: NextRequest) {
  const baseUrl = process.env.NEXT_PUBLIC_BASE_URL || 'http://localhost:3000';
  
  const paymentResult = await verifyAndProcessPayment(
    x402Handler,
    req,
    {
      amount: '50000',
      description: 'Premium Data Access',
      resource: `${baseUrl}/api/paid-example`,
      network: 'solana-devnet',
    }
  );

  if (!paymentResult.success) {
    if ('response' in paymentResult && paymentResult.response) {
      return NextResponse.json(paymentResult.response.body, {
        status: paymentResult.response.status,
      });
    }
    return NextResponse.json(
      { error: 'error' in paymentResult ? paymentResult.error : 'Payment required' },
      { status: 402 }
    );
  }

  const result = {
    message: 'Payment verified! Here is your premium data.',
    data: {
      items: [
        { id: 1, name: 'Premium Item 1', value: 1000 },
        { id: 2, name: 'Premium Item 2', value: 2000 },
        { id: 3, name: 'Premium Item 3', value: 3000 },
      ],
      timestamp: new Date().toISOString(),
    },
  };

  return NextResponse.json(result);
}
