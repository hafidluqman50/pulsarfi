import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { BaseError, ContractFunctionRevertedError, decodeErrorResult, parseEventLogs, type Address, type Hex, type Log } from 'viem';
import { useReadContracts, usePublicClient, useWriteContract } from 'wagmi';
import { IDRX_ABI } from '@/lib/abi/idrx_abi';
import { PULSAR_PROTOCOL_ABI } from '@/lib/abi/pulsar_protocol_abi';
import { PULSAR_STOCK_ABI } from '@/lib/abi/pulsar_stock_abi';
import { useEnsureAppChain } from '@/lib/useEnsureAppChain';
import { appChainId } from '@/lib/wagmi';
import { recordStockTransaction } from './transactionApi';

const HOOK_ERRORS_ABI = [
    {
        type: 'error',
        name: 'WrappedError',
        inputs: [
            { name: 'target', type: 'address' },
            { name: 'selector', type: 'bytes4' },
            { name: 'reason', type: 'bytes' },
            { name: 'details', type: 'bytes' },
        ],
    },
    { type: 'error', name: 'PoolLocked', inputs: [{ name: 'poolId', type: 'bytes32' }] },
    { type: 'error', name: 'EnforcedPause', inputs: [] },
] as const;

// Official Uniswap V4 Quoter on Arbitrum Sepolia; poolManager() returns the PoolManager the protocol uses.
const V4_QUOTER_ADDRESS: Address = '0x7de51022d70a725b508085468052e25e22b5c4c9';
const POOL_QUOTE_REFRESH_MILLISECONDS = 10_000;

const POOL_KEY_COMPONENTS = [
    { name: 'currency0', type: 'address' },
    { name: 'currency1', type: 'address' },
    { name: 'fee', type: 'uint24' },
    { name: 'tickSpacing', type: 'int24' },
    { name: 'hooks', type: 'address' },
] as const;

const V4_QUOTER_ABI = [
    {
        type: 'function',
        name: 'quoteExactInputSingle',
        stateMutability: 'nonpayable',
        inputs: [
            {
                name: 'params',
                type: 'tuple',
                components: [
                    { name: 'poolKey', type: 'tuple', components: POOL_KEY_COMPONENTS },
                    { name: 'zeroForOne', type: 'bool' },
                    { name: 'exactAmount', type: 'uint128' },
                    { name: 'hookData', type: 'bytes' },
                ],
            },
        ],
        outputs: [
            { name: 'amountOut', type: 'uint256' },
            { name: 'gasEstimate', type: 'uint256' },
        ],
    },
] as const;

const HOOK_FEE_EVENTS_ABI = [
    {
        type: 'event',
        name: 'FeesAccrued',
        inputs: [
            { name: 'poolId', type: 'bytes32', indexed: true },
            { name: 'sender', type: 'address', indexed: true },
            { name: 'tradeFee', type: 'uint256', indexed: false },
            { name: 'liquidityFee', type: 'uint256', indexed: false },
        ],
        anonymous: false,
    },
] as const;

export interface ExecuteSwapInput {
    ticker: string;
    wallet_address: Address;
    token_address: Address;
    amount_in: bigint;
    amount_out_min: bigint;
    buy_stock: boolean;
    input_is_stable: boolean;
}

export interface SwapFeeBasisPoints {
    tradeFeeBasisPoints: number;
    liquidityFeeBasisPoints: number;
}

function shortAddress(address: string): string {
    return `${address.slice(0, 6)}...${address.slice(-4)}`;
}

function readHookFeeIdrx(logs: Log[]): bigint {
    const feeLogs = parseEventLogs({ abi: HOOK_FEE_EVENTS_ABI, eventName: 'FeesAccrued', logs });

    return feeLogs.reduce((total, feeLog) => total + feeLog.args.tradeFee + feeLog.args.liquidityFee, BigInt(0));
}

function formatReceivedAmount(amountRaw: bigint, ticker: string, buyStock: boolean): string {
    const formatted = buyStock ? (Number(amountRaw) / 1e18).toFixed(4) : (Number(amountRaw) / 100).toFixed(2);
    const unit = buyStock ? ticker : 'IDRX';

    return `Slippage tolerance exceeded: You can only receive ${formatted} ${unit} for this amount with current pool liquidity.`;
}

function decodeHookErrorName(data: Hex | undefined): string | undefined {
    if (!data) {
        return undefined;
    }

    try {
        const decoded = decodeErrorResult({ abi: HOOK_ERRORS_ABI, data });
        if (decoded.errorName === 'WrappedError') {
            return decodeHookErrorName(decoded.args[2]);
        }

        return decoded.errorName;
    } catch {
        return undefined;
    }
}

function formatSwapError(error: unknown, ticker: string, buyStock: boolean): string {
    if (!(error instanceof BaseError)) {
        return error instanceof Error ? error.message : 'Swap failed';
    }

    const revertError = error.walk((cause) => cause instanceof ContractFunctionRevertedError);
    if (revertError instanceof ContractFunctionRevertedError) {
        const errorName = revertError.data?.errorName ?? decodeHookErrorName(revertError.raw);
        const errorArguments = revertError.data?.args ?? [];

        if (errorName === 'PoolLocked') {
            return 'This pool is closed after an emergency withdraw. Trading resumes after liquidity is added again.';
        }

        if (errorName === 'StockNotFound' || errorName === 'PoolNotFound') {
            return `${String(errorArguments[0] ?? ticker)} pool is not deployed on-chain.`;
        }

        if (errorName === 'KYCRequired') {
            return `Wallet ${shortAddress(String(errorArguments[0] ?? ''))} is not KYC approved.`;
        }

        if (errorName === 'InvalidAmount') {
            return 'Swap amount is invalid.';
        }

        if (errorName === 'EnforcedPause') {
            return 'Trading is paused.';
        }

        if (errorName === 'SlippageExceeded' && errorArguments.length >= 1) {
            return formatReceivedAmount(BigInt(errorArguments[0] as string | number | bigint), ticker, buyStock);
        }

        if (errorName === 'SlippageExceeded') {
            return 'Slippage tolerance exceeded: AMM pool price impact is too high for this amount. Reduce swap size.';
        }
    }

    if (error.shortMessage.includes('User rejected')) {
        return 'User rejected the transaction.';
    }

    if (error.shortMessage.includes('insufficient allowance')) {
        return 'Token allowance is not enough.';
    }

    if (error.shortMessage.includes('insufficient funds')) {
        return 'Wallet balance is not enough for gas or token amount.';
    }

    if (error.shortMessage.includes('execution reverted')) {
        return 'Swap simulation reverted. Check liquidity and slippage.';
    }

    return error.shortMessage;
}

function useSwapFeeBasisPoints(): SwapFeeBasisPoints {
    const protocolAddress = process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS as Address | undefined;
    const { data: feeResults } = useReadContracts({
        contracts: [
            { address: protocolAddress, abi: PULSAR_PROTOCOL_ABI, functionName: 'tradeFeeBasisPoints' },
            { address: protocolAddress, abi: PULSAR_PROTOCOL_ABI, functionName: 'liquidityFeeBasisPoints' },
        ],
        query: { enabled: Boolean(protocolAddress) },
    });

    return {
        tradeFeeBasisPoints: Number(feeResults?.[0]?.result ?? BigInt(0)),
        liquidityFeeBasisPoints: Number(feeResults?.[1]?.result ?? BigInt(0)),
    };
}

// Real output of the pool for amountIn, after price impact and hook fees, read from the V4 Quoter.
function usePoolSwapOutput(ticker: string, amountIn: bigint, buyStock: boolean) {
    const publicClient = usePublicClient();
    const protocolAddress = process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS as Address | undefined;
    const idrxAddress = process.env.NEXT_PUBLIC_IDRX_ADDRESS as Address | undefined;

    return useQuery({
        queryKey: ['pool-swap-output', ticker, amountIn.toString(), buyStock],
        enabled: Boolean(publicClient && protocolAddress && idrxAddress && ticker && amountIn > BigInt(0)),
        refetchInterval: POOL_QUOTE_REFRESH_MILLISECONDS,
        queryFn: async () => {
            const [currency0, currency1, fee, tickSpacing, hooks] = await publicClient!.readContract({
                address: protocolAddress!,
                abi: PULSAR_PROTOCOL_ABI,
                functionName: 'poolKeys',
                args: [ticker],
            }) as readonly [Address, Address, number, number, Address];
            const idrxIsCurrency0 = currency0.toLowerCase() === idrxAddress!.toLowerCase();
            const { result } = await publicClient!.simulateContract({
                address: V4_QUOTER_ADDRESS,
                abi: V4_QUOTER_ABI,
                functionName: 'quoteExactInputSingle',
                args: [{
                    poolKey: { currency0, currency1, fee, tickSpacing, hooks },
                    zeroForOne: buyStock === idrxIsCurrency0,
                    exactAmount: amountIn,
                    hookData: '0x',
                }],
            });

            return result[0];
        },
    });
}

function useExecuteSwap() {
    const publicClient = usePublicClient();
    const queryClient = useQueryClient();
    const { writeContractAsync } = useWriteContract();
    const ensureAppChain = useEnsureAppChain();
    const protocolAddress = process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS as Address | undefined;

    return useMutation({
        mutationFn: async (input: ExecuteSwapInput) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!protocolAddress) {
                throw new Error('Protocol unavailable');
            }

            if (input.amount_in <= BigInt(0)) {
                throw new Error('Swap amount is invalid');
            }

            await ensureAppChain();

            const tokenAbi = input.input_is_stable ? IDRX_ABI : PULSAR_STOCK_ABI;

            try {
                const allowance = await publicClient.readContract({
                    address: input.token_address,
                    abi: tokenAbi,
                    functionName: 'allowance',
                    args: [input.wallet_address, protocolAddress],
                }) as bigint;

                if (allowance < input.amount_in) {
                    const { request: approveRequest } = await publicClient.simulateContract({
                        address: input.token_address,
                        abi: tokenAbi,
                        functionName: 'approve',
                        args: [protocolAddress, input.amount_in],
                        account: input.wallet_address,
                    });
                    const approveHash = await writeContractAsync({ ...approveRequest, chainId: appChainId });
                    await publicClient.waitForTransactionReceipt({ hash: approveHash });
                }
            } catch (error) {
                throw new Error(formatSwapError(error, input.ticker, input.buy_stock));
            }

            let transactionHash: Address;
            try {
                const { request } = await publicClient.simulateContract({
                    address: protocolAddress,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'swap',
                    args: [input.ticker, input.amount_in, input.amount_out_min, input.buy_stock],
                    account: input.wallet_address,
                });
                transactionHash = await writeContractAsync({ ...request, chainId: appChainId });
            } catch (error) {
                throw new Error(formatSwapError(error, input.ticker, input.buy_stock));
            }

            const receipt = await publicClient.waitForTransactionReceipt({ hash: transactionHash });
            const swappedLogs = parseEventLogs({ abi: PULSAR_PROTOCOL_ABI, eventName: 'Swapped', logs: receipt.logs });
            const swapped = swappedLogs[0]?.args;
            if (!swapped) {
                throw new Error('Swapped event not found');
            }

            await recordStockTransaction({
                ticker: input.ticker,
                tx_hash: transactionHash,
                wallet_address: input.wallet_address,
                side: swapped.buyStock ? 'buy' : 'sell',
                idrx_amount: (swapped.buyStock ? swapped.amountIn : swapped.amountOut).toString(),
                stock_amount: (swapped.buyStock ? swapped.amountOut : swapped.amountIn).toString(),
                protocol_fee_idrx: readHookFeeIdrx(receipt.logs).toString(),
                block_number: Number(receipt.blockNumber),
            });

            return transactionHash;
        },
        onSuccess: async (_transactionHash, input) => {
            await queryClient.invalidateQueries({ queryKey: ['market-stocks'] });
            await queryClient.invalidateQueries({ queryKey: ['stock-transactions', input.wallet_address] });
        },
    });
}

export { useExecuteSwap, usePoolSwapOutput, useSwapFeeBasisPoints };
