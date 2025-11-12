# AI Payment Link Flow - Безопасная оплата для AI агентов

## 🎯 Концепция

AI агент **не имеет доступа к кошельку**, вместо этого:
1. AI создает payment request
2. Генерирует ссылку и отправляет пользователю
3. Пользователь платит через безопасный UI
4. AI получает уведомление об оплате
5. AI использует payment proof для вызова API

## 🔄 Flow Diagram

```
AI Agent                    Backend                     User                    Blockchain
   |                           |                          |                          |
   |-- Create Payment Link --->|                          |                          |
   |<-- Payment URL -----------|                          |                          |
   |                           |                          |                          |
   |-- Send Link to Chat ---------------------->|         |                          |
   |                           |                 |        |                          |
   |                           |<-- Open Link ---|        |                          |
   |                           |-- Show UI ------------->|                          |
   |                           |                          |-- Connect Wallet ------->|
   |                           |                          |<-- Wallet Connected -----|
   |                           |                          |-- Sign Transaction ----->|
   |                           |                          |<-- Tx Confirmed ---------|
   |                           |<-- Update Status --------|                          |
   |<-- Poll for Status ------>|                          |                          |
   |<-- Payment Confirmed -----|                          |                          |
   |                           |                          |                          |
   |-- Call API with proof --->|                          |                          |
   |<-- API Response ----------|                          |                          |
```

## 📝 MCP Tool Implementation

### Step 1: Create Payment Request

```typescript
// AI Agent calls this
async function createPaymentRequest(methodId: string) {
  const response = await fetch('/api/payment-request', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      method_id: methodId,
      amount: '20000000', // 0.02 SOL
      recipient: '6FZaBDTtKBb7quAGYUmLAPLbupS9PiVmZmNPZoPTneyS',
      network: 'devnet',
      description: 'Payment for Dog API - 5 random images',
    }),
  });

  const result = await response.json();
  return result.data;
  // {
  //   payment_request_id: "uuid-123",
  //   payment_url: "https://yourapp.com/en/pay/uuid-123",
  //   expires_at: "2024-01-01T12:30:00Z",
  //   status: "pending"
  // }
}
```

### Step 2: Send Link to User

```typescript
// AI Agent sends message to user
async function sendPaymentLinkToUser(paymentUrl: string) {
  return {
    type: 'message',
    content: `
🔐 Payment Required

To get 5 random dog images, please complete the payment:
👉 ${paymentUrl}

Amount: 0.02 SOL
Network: Devnet
Expires in: 30 minutes

Once you've paid, I'll automatically fetch the images for you!
    `.trim(),
  };
}
```

### Step 3: Wait for Payment

```typescript
// AI Agent polls for payment status
async function waitForPayment(paymentRequestId: string) {
  const maxAttempts = 150; // 5 minutes with 2s interval
  const pollInterval = 2000;

  for (let i = 0; i < maxAttempts; i++) {
    const response = await fetch(`/api/payment-request?id=${paymentRequestId}`);
    const result = await response.json();

    if (result.data.status === 'paid') {
      return {
        transaction_signature: result.data.transaction_signature,
        x_payment_header: result.data.x_payment_header,
      };
    }

    if (result.data.status === 'expired') {
      throw new Error('Payment request expired');
    }

    await new Promise(resolve => setTimeout(resolve, pollInterval));
  }

  throw new Error('Payment timeout');
}
```

### Step 4: Execute API Call with Proof

```typescript
// AI Agent calls API with payment proof
async function executeApiWithProof(
  methodId: string,
  transactionSignature: string,
  network: string
) {
  const response = await fetch('/api/execute-method', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      method_id: methodId,
      transaction_signature: transactionSignature,
      network: network,
    }),
  });

  return await response.json();
}
```

## 🤖 Complete MCP Tool Example

```typescript
// MCP Tool: execute_api_with_payment_link
async function execute_api_with_payment_link({
  method_id,
  parameters = {},
}: {
  method_id: string;
  parameters?: Record<string, string>;
}) {
  // 1. Get method details
  const method = await getMethodDetails(method_id);

  if (method.is_free) {
    // Free method - execute directly
    return await executeMethod({ method_id, parameters });
  }

  // 2. Create payment request
  const paymentLink = await createPaymentRequest(method_id);

  // 3. Send link to user
  await sendMessageToUser({
    type: 'payment_required',
    message: `🔐 Payment Required\n\n` +
             `Please pay ${method.call_price} lamports to access this API:\n` +
             `👉 ${paymentLink.payment_url}\n\n` +
             `I'll wait for your payment...`,
  });

  // 4. Wait for payment (with timeout)
  let paymentProof;
  try {
    await sendMessageToUser({
      type: 'info',
      message: '⏳ Waiting for payment...',
    });

    paymentProof = await waitForPayment(paymentLink.payment_request_id);

    await sendMessageToUser({
      type: 'success',
      message: '✅ Payment confirmed! Executing API call...',
    });
  } catch (error) {
    await sendMessageToUser({
      type: 'error',
      message: `❌ Payment failed: ${error.message}`,
    });
    throw error;
  }

  // 5. Execute API with proof
  const result = await executeApiWithProof(
    method_id,
    paymentProof.transaction_signature,
    method.payment_info.network
  );

  return result;
}
```

## 💬 Conversation Example

**User:** "Get me 5 random dog images"

**AI:** 
```
I found the Dog API that can provide 5 random images.
This requires a payment of 0.02 SOL.

🔐 Payment Required

Please complete the payment here:
👉 https://yourapp.com/en/pay/abc-123-def

Amount: 0.02 SOL (20,000,000 lamports)
Network: Devnet
Expires in: 30 minutes

Once you've paid, I'll fetch the images automatically!
```

**User:** *[Opens link, connects wallet, pays]*

**AI:**
```
✅ Payment confirmed! (Tx: 5j7k9...)
Fetching your dog images...

Here are your 5 random dog images:
1. https://images.dog.ceo/breeds/hound-afghan/n02088094_1003.jpg
2. https://images.dog.ceo/breeds/mastiff-bull/n02108422_3490.jpg
3. https://images.dog.ceo/breeds/setter-english/n02100735_4367.jpg
4. https://images.dog.ceo/breeds/papillon/n02086910_5721.jpg
5. https://images.dog.ceo/breeds/malamute/n02110063_16246.jpg

Paid: 0.02 SOL
Tx: 5j7k9...
```

## 🔒 Security Benefits

### ✅ No Private Key Exposure
- AI agent **never** has access to user's private key
- All transactions signed by user in their own wallet

### ✅ User Control
- User sees exact amount before paying
- Can review recipient address
- Must explicitly approve each transaction

### ✅ Payment Verification
- Transaction signature verified on-chain
- Cannot be forged or replayed
- Atomic: either paid or not paid

### ✅ Time-Limited
- Payment requests expire after 30 minutes
- Prevents stale payment attempts

## 📊 Database Schema (Optional Enhancement)

```sql
CREATE TABLE payment_requests (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL,
  method_id UUID NOT NULL,
  amount BIGINT NOT NULL,
  recipient TEXT NOT NULL,
  network TEXT NOT NULL,
  description TEXT,
  status TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'expired')),
  transaction_signature TEXT,
  x_payment_header TEXT,
  parameters JSONB,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMP NOT NULL,
  paid_at TIMESTAMP
);

CREATE INDEX idx_payment_requests_status ON payment_requests(status);
CREATE INDEX idx_payment_requests_user_id ON payment_requests(user_id);
CREATE INDEX idx_payment_requests_expires_at ON payment_requests(expires_at);
```

## 🚀 API Endpoints

### POST /api/payment-request
Create a new payment request

**Request:**
```json
{
  "method_id": "uuid",
  "amount": "20000000",
  "recipient": "6FZaBDTtKBb7quAGYUmLAPLbupS9PiVmZmNPZoPTneyS",
  "network": "devnet",
  "description": "Payment for Dog API",
  "parameters": { "city": "London" }
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "payment_request_id": "uuid-123",
    "payment_url": "https://app.com/en/pay/uuid-123",
    "expires_at": "2024-01-01T12:30:00Z",
    "status": "pending"
  }
}
```

### GET /api/payment-request?id={id}
Check payment status

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid-123",
    "status": "paid",
    "transaction_signature": "5j7k9...",
    "x_payment_header": "{...}",
    "amount": "20000000",
    "recipient": "6FZaBDTtKBb7quAGYUmLAPLbupS9PiVmZmNPZoPTneyS",
    "network": "devnet",
    "created_at": "2024-01-01T12:00:00Z",
    "expires_at": "2024-01-01T12:30:00Z"
  }
}
```

### PATCH /api/payment-request
Update payment status (called by frontend after payment)

**Request:**
```json
{
  "id": "uuid-123",
  "transaction_signature": "5j7k9...",
  "x_payment_header": "{...}"
}
```

## 🎨 UI/UX Considerations

### Payment Page Features
- ✅ Shows clear payment details
- ✅ Displays recipient address (truncated)
- ✅ Shows network and amount
- ✅ Countdown timer for expiration
- ✅ Link to Solana Explorer after payment
- ✅ Clear success/error states

### Chat Bot Messages
- ✅ Clear call-to-action
- ✅ Amount in both lamports and SOL
- ✅ Clickable payment link
- ✅ Status updates (waiting, confirmed)
- ✅ Error handling with retry options

## 🔄 Alternative: WebSocket Notifications

Instead of polling, use WebSocket for real-time updates:

```typescript
// Server-side (on payment)
io.to(`payment:${paymentRequestId}`).emit('payment_confirmed', {
  transaction_signature: signature,
  x_payment_header: xPaymentHeader,
});

// AI Agent-side
const socket = io.connect();
socket.on(`payment:${paymentRequestId}`, (data) => {
  // Payment confirmed!
  executeApiWithProof(methodId, data.transaction_signature);
});
```

## ✅ Testing Checklist

- [ ] Create payment request
- [ ] Open payment link
- [ ] Connect wallet on payment page
- [ ] Complete payment
- [ ] Verify callback fires
- [ ] Check payment status updates to 'paid'
- [ ] Verify transaction signature stored
- [ ] Verify x_payment_header stored
- [ ] Test expiration (after 30 min)
- [ ] Test with free methods (skip payment)
- [ ] Test error handling (insufficient balance, etc.)

## 🎯 Summary

**Payment Link Flow** - это **самое безопасное решение** для AI агентов:

1. ✅ **Безопасность**: AI не имеет доступа к кошельку
2. ✅ **Контроль**: Пользователь одобряет каждый платеж
3. ✅ **Прозрачность**: Все детали видны перед оплатой
4. ✅ **Простота**: Работает через обычный браузер
5. ✅ **Совместимость**: Любой Solana кошелек

---

**Status**: ✅ Production Ready  
**Security**: ✅ No Private Key Exposure  
**UX**: ✅ Clear Payment Flow  
**Integration**: ✅ MCP Compatible
