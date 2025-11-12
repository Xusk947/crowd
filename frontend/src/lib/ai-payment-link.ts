type CreatePaymentLinkParams = {
  method_id: string;
  amount: string;
  recipient: string;
  network: string;
  description?: string;
  parameters?: Record<string, string>;
};

type PaymentLinkResponse = {
  payment_request_id: string;
  payment_url: string;
  expires_at: string;
  status: 'pending' | 'paid' | 'expired';
};

type PaymentStatus = {
  status: 'pending' | 'paid' | 'expired';
  transaction_signature?: string;
  x_payment_header?: string;
};

export async function createPaymentLink(
  params: CreatePaymentLinkParams
): Promise<PaymentLinkResponse> {
  const response = await fetch('/api/payment-request', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(params),
  });

  if (!response.ok) {
    throw new Error('Failed to create payment link');
  }

  const result = await response.json();
  
  if (!result.success) {
    throw new Error(result.error || 'Failed to create payment link');
  }

  return result.data;
}

export async function checkPaymentStatus(
  paymentRequestId: string
): Promise<PaymentStatus> {
  const response = await fetch(`/api/payment-request?id=${paymentRequestId}`);

  if (!response.ok) {
    throw new Error('Failed to check payment status');
  }

  const result = await response.json();
  
  if (!result.success) {
    throw new Error(result.error || 'Failed to check payment status');
  }

  return {
    status: result.data.status,
    transaction_signature: result.data.transaction_signature,
    x_payment_header: result.data.x_payment_header,
  };
}

export async function waitForPayment(
  paymentRequestId: string,
  options: {
    timeout?: number;
    pollInterval?: number;
  } = {}
): Promise<PaymentStatus> {
  const timeout = options.timeout || 300000;
  const pollInterval = options.pollInterval || 2000;
  const startTime = Date.now();

  while (Date.now() - startTime < timeout) {
    const status = await checkPaymentStatus(paymentRequestId);

    if (status.status === 'paid') {
      return status;
    }

    if (status.status === 'expired') {
      throw new Error('Payment request expired');
    }

    await new Promise(resolve => setTimeout(resolve, pollInterval));
  }

  throw new Error('Payment timeout');
}

export async function executeMethodWithPaymentLink(
  methodId: string,
  amount: string,
  recipient: string,
  network: string,
  parameters?: Record<string, string>,
  description?: string
): Promise<{
  payment_url: string;
  payment_request_id: string;
  waitForPayment: () => Promise<PaymentStatus>;
}> {
  const paymentLink = await createPaymentLink({
    method_id: methodId,
    amount,
    recipient,
    network,
    description,
    parameters,
  });

  return {
    payment_url: paymentLink.payment_url,
    payment_request_id: paymentLink.payment_request_id,
    waitForPayment: () => waitForPayment(paymentLink.payment_request_id),
  };
}
