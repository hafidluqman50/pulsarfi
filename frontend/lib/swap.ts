import { formatUnits, parseUnits, type Address } from 'viem';
import type { MarketStock } from '@/http/market/priceApi';
import type { SwapFeeBasisPoints } from '@/http/market/swapHooks';
import { fmtIDRX, fmtNum, PStock, Token } from '@/lib/data';

export type MarketToken = PStock & { contractAddress?: Address };

export interface SwapQuote {
    inputAmount: number;
    rate: number;
    grossOutputAmount: number;
    outputAmount: number;
    minReceived: number;
    amountIn: bigint;
    amountOutMin: bigint;
    rateSummary: string;
    tradeFeeBasisPoints: number;
    liquidityFeeBasisPoints: number;
    tradeFeeIdrx: number;
    liquidityFeeIdrx: number;
}

const BASIS_POINTS = 10_000;

export function toMarketToken(stock: MarketStock): MarketToken {
    return {
        ticker: stock.ticker,
        name: stock.stock_name,
        sector: stock.sector ?? '',
        price: stock.pool_price || 0,
        change24h: stock.change_24h ?? 0,
        supply: 0,
        ipo: stock.idx_ticker || stock.ticker,
        contractAddress: stock.contract_address as Address | undefined,
        isStable: false,
    };
}

export function tokenDecimals(token: Token): number {
    return token.isStable ? 2 : 18;
}

export function tokenAddress(token: Token, idrxAddress?: Address): Address | undefined {
    if (token.isStable) {
        return idrxAddress;
    }

    return (token as MarketToken).contractAddress;
}

export function stockTickerForSwap(input: Token, output: Token): string {
    return input.isStable ? output.ticker : input.ticker;
}

export function unitsFromNumber(value: number, decimals: number): bigint {
    return parseUnits(value.toFixed(Math.min(decimals, 6)), decimals);
}

export function unitsFromDecimalInput(value: string, decimals: number): bigint {
    const [whole = '0', fraction = ''] = (value || '0').split('.');
    const normalized = fraction ? `${whole || '0'}.${fraction.slice(0, decimals)}` : whole || '0';

    return parseUnits(normalized, decimals);
}

export function buildSwapQuote(
    input: Token,
    output: Token,
    rawAmount: string,
    slippage: number,
    fees: SwapFeeBasisPoints,
    poolAmountOut?: bigint,
): SwapQuote {
    const inputAmount = parseFloat(rawAmount) || 0;
    const rate = output.price > 0 ? input.price / output.price : 0;
    const grossOutputAmount = inputAmount * rate;
    const totalFeeBasisPoints = fees.tradeFeeBasisPoints + fees.liquidityFeeBasisPoints;
    const outputDecimals = tokenDecimals(output);
    const outputAmount = poolAmountOut !== undefined
        ? Number(formatUnits(poolAmountOut, outputDecimals))
        : grossOutputAmount * (1 - totalFeeBasisPoints / BASIS_POINTS);
    const slippageBasisPoints = BigInt(Math.round(slippage * 100));
    const amountOutMin = poolAmountOut !== undefined
        ? poolAmountOut * (BigInt(BASIS_POINTS) - slippageBasisPoints) / BigInt(BASIS_POINTS)
        : unitsFromNumber(outputAmount * (1 - slippage / 100), outputDecimals);
    const minReceived = Number(formatUnits(amountOutMin, outputDecimals));
    const idrxLegAmount = input.isStable ? inputAmount : grossOutputAmount;
    const rateSummary = output.price > 0 && input.isStable && !output.isStable
        ? `1 ${output.ticker} = ${fmtIDRX(output.price)}`
        : `1 ${input.ticker} = ${rate.toFixed(4)} ${output.ticker}`;

    return {
        inputAmount,
        rate,
        grossOutputAmount,
        outputAmount,
        minReceived,
        amountIn: unitsFromDecimalInput(rawAmount, tokenDecimals(input)),
        amountOutMin,
        rateSummary,
        tradeFeeBasisPoints: fees.tradeFeeBasisPoints,
        liquidityFeeBasisPoints: fees.liquidityFeeBasisPoints,
        tradeFeeIdrx: idrxLegAmount * fees.tradeFeeBasisPoints / BASIS_POINTS,
        liquidityFeeIdrx: idrxLegAmount * fees.liquidityFeeBasisPoints / BASIS_POINTS,
    };
}

export function swapToastDescription(input: Token, output: Token, quote: SwapQuote): string {
    return `${fmtNum(quote.inputAmount)} ${input.ticker} -> ${fmtNum(quote.outputAmount, 2)} ${output.ticker}`;
}
