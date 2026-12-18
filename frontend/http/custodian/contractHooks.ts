import { useMutation, useQueryClient } from '@tanstack/react-query';
import { BaseError, ContractFunctionRevertedError, encodePacked, keccak256, type Address } from 'viem';
import { useAccount, usePublicClient, useReadContract, useReadContracts, useWriteContract } from 'wagmi';
import { IDRX_ABI } from '@/lib/abi/idrx_abi';
import { PULSAR_PROTOCOL_ABI } from '@/lib/abi/pulsar_protocol_abi';
import { useEnsureAppChain } from '@/lib/useEnsureAppChain';
import { appChainId } from '@/lib/wagmi';
import { createWalletVerification, recordMintExecution, recordMintRejectExecution, recordRedeemExecution, recordRedeemRejectionExecution } from './custodianApi';

const PROTOCOL_ADDRESS = process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS as Address;
const MINT_THRESHOLD = 3;
const SQRT_PRICE_LOWER_FACTOR = BigInt(994_987);
const SQRT_PRICE_UPPER_FACTOR = BigInt(1_004_987);
const SQRT_PRICE_FACTOR_SCALE = BigInt(1_000_000);

const SWAP_HOOK_FEES_ABI = [
    { type: 'function', name: 'accruedTradeFees', inputs: [], outputs: [{ name: '', type: 'uint256' }], stateMutability: 'view' },
    { type: 'function', name: 'accruedLiquidityFees', inputs: [], outputs: [{ name: '', type: 'uint256' }], stateMutability: 'view' },
] as const;

type ProposalVoteFunction = 'approveMint' | 'rejectMint' | 'approveRedeem' | 'rejectRedeem';

export interface RequestMintParams {
    ticker: string;
    stockName: string;
    idxTicker: string;
    tokenAmount: bigint;
    idrxAmount: bigint;
    attestationHash: `0x${string}`;
    initialSqrtPriceX96: bigint;
    sqrtPriceLowerX96: bigint;
    sqrtPriceUpperX96: bigint;
}

export interface MintSqrtPrices {
    initialSqrtPriceX96: bigint;
    sqrtPriceLowerX96: bigint;
    sqrtPriceUpperX96: bigint;
}

export interface CustodianFeePanel {
    tradeFees: bigint;
    liquidityFees: bigint;
    carriedLiquidityFees: bigint;
    minimumDistributionThreshold: bigint;
    activityPoints: bigint;
    totalActivityPoints: bigint;
    isLoading: boolean;
}

export interface RecordKYCParams {
    walletAddress: Address;
    type: 'retail' | 'institution';
    fullName: string;
    email: string;
    document: File;
}

export function buildAttestationHash(ticker: string, quantity: string, idrxAmount: bigint): `0x${string}` {
    return keccak256(encodePacked(['string', 'string', 'uint256'], [ticker, quantity, idrxAmount]));
}

function squareRoot(value: bigint): bigint {
    if (value < BigInt(2)) {
        return value;
    }

    let current = value;
    let next = (current + BigInt(1)) / BigInt(2);
    while (next < current) {
        current = next;
        next = (current + value / current) / BigInt(2);
    }

    return current;
}

export function buildMintSqrtPrices(idrxAmount: bigint, tokenAmount: bigint): MintSqrtPrices {
    if (tokenAmount <= BigInt(0) || idrxAmount <= BigInt(0)) {
        return { initialSqrtPriceX96: BigInt(0), sqrtPriceLowerX96: BigInt(0), sqrtPriceUpperX96: BigInt(0) };
    }

    const initialSqrtPriceX96 = squareRoot((idrxAmount << BigInt(192)) / tokenAmount);

    return {
        initialSqrtPriceX96,
        sqrtPriceLowerX96: initialSqrtPriceX96 * SQRT_PRICE_LOWER_FACTOR / SQRT_PRICE_FACTOR_SCALE,
        sqrtPriceUpperX96: initialSqrtPriceX96 * SQRT_PRICE_UPPER_FACTOR / SQRT_PRICE_FACTOR_SCALE,
    };
}

function formatProtocolError(error: unknown, fallback: string): string {
    if (!(error instanceof BaseError)) {
        return error instanceof Error ? error.message : fallback;
    }

    const revertError = error.walk((cause) => cause instanceof ContractFunctionRevertedError);
    if (revertError instanceof ContractFunctionRevertedError) {
        const errorName = revertError.data?.errorName;
        const errorArguments = revertError.data?.args ?? [];

        if (errorName === 'ProposalNotFound' || errorName === 'RedeemRequestNotFound') {
            return `Request #${String(errorArguments[0] ?? '')} not found on-chain.`;
        }

        if (errorName === 'ProposalClosed' || errorName === 'RedeemRequestAlreadyProcessed') {
            return `Request #${String(errorArguments[0] ?? '')} is already closed.`;
        }

        if (errorName === 'AlreadyVoted') {
            return 'This wallet already voted on this request.';
        }

        if (errorName === 'ThresholdNotMet' || errorName === 'RedeemThresholdNotMet') {
            return `Need ${String(errorArguments[2] ?? MINT_THRESHOLD)} votes before execute. Current ${String(errorArguments[1] ?? 0)}/${String(errorArguments[2] ?? MINT_THRESHOLD)}.`;
        }

        if (errorName === 'ProposalExpired') {
            return `Request #${String(errorArguments[0] ?? '')} expired after 7 days. Close it to free the ticker.`;
        }

        if (errorName === 'ProposalNotExpired' || errorName === 'RedeemRequestNotExpired') {
            return `Request #${String(errorArguments[0] ?? '')} has not expired yet.`;
        }

        if (errorName === 'PoolPriceOutOfBounds') {
            return 'The pool price moved outside the allowed range for this mint.';
        }

        if (errorName === 'MintRequestPending') {
            return `A mint request for ${String(errorArguments[0] ?? '')} is already pending.`;
        }

        if (errorName === 'BelowDistributionThreshold') {
            return 'Fees are below the minimum distribution threshold.';
        }

        if (errorName === 'EnforcedPause') {
            return 'The protocol is paused.';
        }

        if (errorName === 'AccessControlUnauthorizedAccount') {
            return 'This wallet does not hold the custodian role.';
        }
    }

    if (error.shortMessage.includes('User rejected')) {
        return 'User rejected the transaction.';
    }

    return error.shortMessage;
}

async function ensureIdrxAllowance(
    publicClient: NonNullable<ReturnType<typeof usePublicClient>>,
    writeContractAsync: ReturnType<typeof useWriteContract>['writeContractAsync'],
    owner: Address,
    amount: bigint,
) {
    if (amount <= BigInt(0)) {
        return;
    }

    const idrxAddress = await publicClient.readContract({ address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'idrx' });
    const allowance = await publicClient.readContract({
        address: idrxAddress,
        abi: IDRX_ABI,
        functionName: 'allowance',
        args: [owner, PROTOCOL_ADDRESS],
    }) as bigint;

    if (allowance >= amount) {
        return;
    }

    const balance = await publicClient.readContract({
        address: idrxAddress,
        abi: IDRX_ABI,
        functionName: 'balanceOf',
        args: [owner],
    }) as bigint;

    if (balance < amount) {
        throw new Error(`IDRX balance is not enough for LP funding. Need ${amount.toString()}, balance ${balance.toString()}.`);
    }

    const { request } = await publicClient.simulateContract({
        address: idrxAddress,
        abi: IDRX_ABI,
        functionName: 'approve',
        args: [PROTOCOL_ADDRESS, amount],
        account: owner,
    });
    const approveHash = await writeContractAsync({ ...request, chainId: appChainId });
    await publicClient.waitForTransactionReceipt({ hash: approveHash });
}

function useRequestMint() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (params: RequestMintParams) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            if (params.initialSqrtPriceX96 <= BigInt(0)) {
                throw new Error('Initial price is not available');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'requestMint',
                    args: [
                        params.ticker,
                        params.stockName,
                        params.idxTicker,
                        params.tokenAmount,
                        params.idrxAmount,
                        params.attestationHash,
                        params.initialSqrtPriceX96,
                        params.sqrtPriceLowerX96,
                        params.sqrtPriceUpperX96,
                    ],
                    account: address,
                });

                return await writeContractAsync({ ...request, chainId: appChainId });
            } catch (error) {
                throw new Error(formatProtocolError(error, 'requestMint simulation failed'));
            }
        },
    });
}

function useProposalVote(functionName: ProposalVoteFunction) {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (requestId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName,
                    args: [requestId],
                    account: address,
                });

                return await writeContractAsync({ ...request, chainId: appChainId });
            } catch (error) {
                throw new Error(formatProtocolError(error, `${functionName} simulation failed`));
            }
        },
    });
}

function useApproveMint() {
    return useProposalVote('approveMint');
}

function useRejectMint() {
    return useProposalVote('rejectMint');
}

function useApproveRedeem() {
    return useProposalVote('approveRedeem');
}

function useRejectRedeem() {
    return useProposalVote('rejectRedeem');
}

function useExecuteMint() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (proposalId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const proposal = await publicClient.readContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'proposals',
                    args: [proposalId],
                });
                const ticker = proposal[0];
                const idrxAmount = proposal[4];

                await ensureIdrxAllowance(publicClient, writeContractAsync, address, idrxAmount);

                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'executeMint',
                    args: [proposalId],
                    account: address,
                });
                const executeHash = await writeContractAsync({ ...request, chainId: appChainId });
                await publicClient.waitForTransactionReceipt({ hash: executeHash });

                const stockAddress = await publicClient.readContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'stocks',
                    args: [ticker],
                });

                await recordMintExecution(Number(proposalId), executeHash, stockAddress);

                return executeHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'executeMint simulation failed'));
            }
        },
    });
}

function useExecuteRejectMint() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (proposalId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'executeRejectMint',
                    args: [proposalId],
                    account: address,
                });
                const rejectHash = await writeContractAsync({ ...request, chainId: appChainId });
                await publicClient.waitForTransactionReceipt({ hash: rejectHash });
                await recordMintRejectExecution(Number(proposalId), rejectHash);

                return rejectHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'executeRejectMint simulation failed'));
            }
        },
    });
}

function useCloseExpiredMint() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (proposalId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'closeExpiredMint',
                    args: [proposalId],
                    account: address,
                });
                const closeHash = await writeContractAsync({ ...request, chainId: appChainId });
                await publicClient.waitForTransactionReceipt({ hash: closeHash });
                await recordMintRejectExecution(Number(proposalId), closeHash);

                return closeHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'closeExpiredMint simulation failed'));
            }
        },
    });
}

function useCloseExpiredRedeem() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (requestId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'closeExpiredRedeem',
                    args: [requestId],
                    account: address,
                });
                const closeHash = await writeContractAsync({ ...request, chainId: appChainId });
                const receipt = await publicClient.waitForTransactionReceipt({ hash: closeHash });
                await recordRedeemRejectionExecution(Number(requestId), closeHash, Number(receipt.blockNumber));

                return closeHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'closeExpiredRedeem simulation failed'));
            }
        },
    });
}

function useExecuteRedeem() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (requestId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'executeRedeem',
                    args: [requestId],
                    account: address,
                });
                const executeHash = await writeContractAsync({ ...request, chainId: appChainId });
                const receipt = await publicClient.waitForTransactionReceipt({ hash: executeHash });
                await recordRedeemExecution(Number(requestId), executeHash, Number(receipt.blockNumber));

                return executeHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'executeRedeem simulation failed'));
            }
        },
    });
}

function useExecuteRejectRedeem() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();

    return useMutation({
        mutationFn: async (requestId: bigint) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            try {
                const { request } = await publicClient.simulateContract({
                    address: PROTOCOL_ADDRESS,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'executeReject',
                    args: [requestId],
                    account: address,
                });
                const rejectHash = await writeContractAsync({ ...request, chainId: appChainId });
                const receipt = await publicClient.waitForTransactionReceipt({ hash: rejectHash });
                await recordRedeemRejectionExecution(Number(requestId), rejectHash, Number(receipt.blockNumber));

                return rejectHash;
            } catch (error) {
                throw new Error(formatProtocolError(error, 'executeReject simulation failed'));
            }
        },
    });
}

function useCustodianFeePanel(): CustodianFeePanel {
    const { address } = useAccount();
    const { data: swapHookAddress } = useReadContract({ address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'swapHook' });
    const { data: activityPeriod } = useReadContract({ address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'activityPeriod' });
    const period = activityPeriod ?? BigInt(0);
    const caller = address ?? '0x0000000000000000000000000000000000000000';
    const hookAddress = swapHookAddress ?? '0x0000000000000000000000000000000000000000';

    const { data: feeResults, isLoading } = useReadContracts({
        contracts: [
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'accumulatedTradeFees' },
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'accumulatedLiquidityFees' },
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'carriedLiquidityFees' },
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'minimumDistributionThreshold' },
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'activityPoints', args: [period, caller] },
            { address: PROTOCOL_ADDRESS, abi: PULSAR_PROTOCOL_ABI, functionName: 'totalActivityPoints', args: [period] },
            { address: hookAddress, abi: SWAP_HOOK_FEES_ABI, functionName: 'accruedTradeFees' },
            { address: hookAddress, abi: SWAP_HOOK_FEES_ABI, functionName: 'accruedLiquidityFees' },
        ],
        query: { enabled: Boolean(PROTOCOL_ADDRESS && swapHookAddress && activityPeriod !== undefined), refetchInterval: 60_000 },
    });

    const readAmount = (resultIndex: number): bigint => (feeResults?.[resultIndex]?.result as bigint | undefined) ?? BigInt(0);

    return {
        tradeFees: readAmount(0) + readAmount(6),
        liquidityFees: readAmount(1) + readAmount(7),
        carriedLiquidityFees: readAmount(2),
        minimumDistributionThreshold: readAmount(3),
        activityPoints: readAmount(4),
        totalActivityPoints: readAmount(5),
        isLoading,
    };
}

function useRecordKYC() {
    const { writeContractAsync } = useWriteContract();
    const publicClient = usePublicClient();
    const { address } = useAccount();
    const ensureAppChain = useEnsureAppChain();
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: async (params: RecordKYCParams) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!address) {
                throw new Error('Wallet not connected');
            }

            await ensureAppChain();

            const { request } = await publicClient.simulateContract({
                address: PROTOCOL_ADDRESS,
                abi: PULSAR_PROTOCOL_ABI,
                functionName: 'approveKYC',
                args: [params.walletAddress],
                account: address,
            });
            const approvalHash = await writeContractAsync({ ...request, chainId: appChainId });
            await publicClient.waitForTransactionReceipt({ hash: approvalHash });

            const verificationForm = new FormData();
            verificationForm.append('wallet_address', params.walletAddress);
            verificationForm.append('type', params.type);
            verificationForm.append('full_name', params.fullName);
            verificationForm.append('email', params.email);
            verificationForm.append('approval_tx_hash', approvalHash);
            verificationForm.append('document', params.document);
            await createWalletVerification(verificationForm);

            return approvalHash;
        },
        onSuccess: async () => {
            await queryClient.invalidateQueries({ queryKey: ['custodian'] });
        },
    });
}

export {
    useApproveMint,
    useApproveRedeem,
    useCustodianFeePanel,
    useExecuteMint,
    useExecuteRedeem,
    useCloseExpiredMint,
    useCloseExpiredRedeem,
    useExecuteRejectMint,
    useExecuteRejectRedeem,
    useRecordKYC,
    useRejectMint,
    useRejectRedeem,
    useRequestMint,
};
