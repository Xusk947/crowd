import { X402PaymentHandler } from 'x402-solana/server';
import { NextRequest } from 'next/server';

const USDC_DEVNET_MINT = '4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU';
const USDC_MAINNET_MINT = 'EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v';

export type X402Config = {
  network?: 'solana-devnet' | 'solana';
  treasuryAddress?: string;
  facilitatorUrl?: string;
};

export function createX402Handler(config?: X402Config) {
  const network = config?.network || 'solana-devnet';
  const treasuryAddress = config?.treasuryAddress || process.env.TREASURY_WALLET_ADDRESS;
  const facilitatorUrl = config?.facilitatorUrl || 'https://facilitator.payai.network';

  if (!treasuryAddress) {
    throw new Error('Treasury wallet address is required. Set TREASURY_WALLET_ADDRESS env variable.');
  }

  return new X402PaymentHandler({
    network: network as 'solana-devnet' | 'solana',
    treasuryAddress,
    facilitatorUrl,
  });
}

export type PaymentRequirementsConfig = {
  amount: string;
  description: string;
  resource: string;
  network?: 'solana-devnet' | 'solana';
};

export async function createPaymentRequirements(
  handler: X402PaymentHandler,
  config: PaymentRequirementsConfig
) {
  const network = config.network || 'solana-devnet';
  const tokenAddress = network === 'solana' ? USDC_MAINNET_MINT : USDC_DEVNET_MINT;

  return handler.createPaymentRequirements({
    price: {
      amount: config.amount,
      asset: {
        address: tokenAddress,
        decimals: 6,
      },
    },
    network,
    config: {
      description: config.description,
      resource: config.resource as `${string}://${string}`,
    },
  });
}

export async function verifyAndProcessPayment(
  handler: X402PaymentHandler,
  req: NextRequest,
  paymentConfig: PaymentRequirementsConfig
) {
  const paymentHeader = handler.extractPayment(req.headers);
  const paymentRequirements = await createPaymentRequirements(handler, paymentConfig);

  if (!paymentHeader) {
    return {
      success: false,
      response: handler.create402Response(paymentRequirements),
    };
  }

  const verified = await handler.verifyPayment(paymentHeader, paymentRequirements);

  if (!verified) {
    return {
      success: false,
      error: 'Invalid payment',
    };
  }

  await handler.settlePayment(paymentHeader, paymentRequirements);

  return {
    success: true,
    paymentHeader,
  };
}
