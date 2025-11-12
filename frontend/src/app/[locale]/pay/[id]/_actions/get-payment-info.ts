'use server';

import { getPaymentInfo } from '@/app/_api/payment';

export async function fetchPaymentInfo(id: string) {
  console.log('[fetchPaymentInfo] Fetching payment info for session_id:', id);
  const result = await getPaymentInfo(id);
  console.log('[fetchPaymentInfo] Result:', JSON.stringify(result, null, 2));
  return result;
}
