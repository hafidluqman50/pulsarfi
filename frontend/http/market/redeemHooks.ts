import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type Address, BaseError, ContractFunctionRevertedError, parseEventLogs, type PublicClient } from 'viem';
import { usePublicClient, useWriteContract } from 'wagmi';
import { IDRX_ABI } from '@/lib/abi/idrx_abi';
import { PULSAR_PROTOCOL_ABI } from '@/lib/abi/pulsar_protocol_abi';
import { PULSAR_STOCK_ABI } from '@/lib/abi/pulsar_stock_abi';
import { useEnsureAppChain } from '@/lib/useEnsureAppChain';
import { appChainId } from '@/lib/wagmi';
import { buildAttestationHash } from '@/http/custodian/contractHooks';
import { recordRedeemRequest } from './redeemApi';

export interface RequestRedeemInput {
    ticker: string;
    tokenAmount: bigint;
    walletAddress: Address;
    stockContractAddress: Address;
}

const BASIS_POINTS = BigInt(10_000);
const FEE_MARGIN_PERCENT = BigInt(102);

function shortAddress(address: string): string {
    return `${address.slice(0, 6)}...${address.slice(-4)}`;
}

function formatRedeemError(error: unknown): string {
    if (!(error instanceof BaseError)) {
        return error instanceof Error ? error.message : 'Redeem failed';
    }

    const revertError = error.walk((cause) => cause instanceof ContractFunctionRevertedError);
    if (revertError instanceof ContractFunctionRevertedError) {
        const errorName = revertError.data?.errorName;
        const errorArguments = revertError.data?.args ?? [];

        if (errorName === 'KYCRequired') {
            return `Wallet ${shortAddress(String(errorArguments[0] ?? ''))} is not KYC verified. Contact the custodian to get verified.`;
        }

        if (errorName === 'StockNotFound') {
            return `Token ${String(errorArguments[0] ?? '')} not found in protocol.`;
        }

        if (errorName === 'RedeemFeeTooHigh') {
            return 'The redeem fee moved above your limit. Please try again.';
        }
    }

    if (error.shortMessage.includes('User rejected')) {
        return 'Transaction rejected by user.';
    }

    if (error.shortMessage.includes('insufficient allowance')) {
        return 'Insufficient token allowance.';
    }

    if (error.shortMessage.includes('insufficient funds')) {
        return 'Insufficient balance for gas.';
    }

    return error.shortMessage;
}

async function quoteMaximumFeeIdrx(publicClient: PublicClient, protocolAddress: Address, input: RequestRedeemInput): Promise<bigint> {
    const feeBasisPoints = await publicClient.readContract({
        address: protocolAddress,
        abi: PULSAR_PROTOCOL_ABI,
        functionName: 'redeemFeeBasisPoints',
    });

    if (feeBasisPoints === BigInt(0)) {
        return BigInt(0);
    }

    const idrxValue = await publicClient.readContract({
        address: protocolAddress,
        abi: PULSAR_PROTOCOL_ABI,
        functionName: 'quoteStockToIdrx',
        args: [input.ticker, input.tokenAmount],
    });
    const quotedFeeIdrx = idrxValue * feeBasisPoints / BASIS_POINTS;

    return quotedFeeIdrx * FEE_MARGIN_PERCENT / BigInt(100);
}

function useRequestRedeem() {
    const publicClient = usePublicClient();
    const queryClient = useQueryClient();
    const { writeContractAsync } = useWriteContract();
    const ensureAppChain = useEnsureAppChain();
    const protocolAddress = process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS as Address | undefined;
    const idrxAddress = process.env.NEXT_PUBLIC_IDRX_ADDRESS as Address | undefined;

    async function approveIfNeeded(tokenAddress: Address, tokenAbi: typeof IDRX_ABI | typeof PULSAR_STOCK_ABI, owner: Address, spender: Address, amount: bigint) {
        if (!publicClient || amount === BigInt(0)) {
            return;
        }

        const allowance = await publicClient.readContract({
            address: tokenAddress,
            abi: tokenAbi,
            functionName: 'allowance',
            args: [owner, spender],
        }) as bigint;

        if (allowance >= amount) {
            return;
        }

        const { request: approveRequest } = await publicClient.simulateContract({
            address: tokenAddress,
            abi: tokenAbi,
            functionName: 'approve',
            args: [spender, amount],
            account: owner,
        });
        const approveHash = await writeContractAsync({ ...approveRequest, chainId: appChainId });
        await publicClient.waitForTransactionReceipt({ hash: approveHash });
    }

    return useMutation({
        mutationFn: async (input: RequestRedeemInput) => {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            if (!protocolAddress || !idrxAddress) {
                throw new Error('Protocol unavailable');
            }

            await ensureAppChain();

            let transactionHash: Address;
            try {
                await approveIfNeeded(input.stockContractAddress, PULSAR_STOCK_ABI, input.walletAddress, protocolAddress, input.tokenAmount);

                const maximumFeeIdrx = await quoteMaximumFeeIdrx(publicClient, protocolAddress, input);
                await approveIfNeeded(idrxAddress, IDRX_ABI, input.walletAddress, protocolAddress, maximumFeeIdrx);

                const { request } = await publicClient.simulateContract({
                    address: protocolAddress,
                    abi: PULSAR_PROTOCOL_ABI,
                    functionName: 'requestRedeem',
                    args: [input.ticker, input.tokenAmount, maximumFeeIdrx],
                    account: input.walletAddress,
                });
                transactionHash = await writeContractAsync({ ...request, chainId: appChainId });
            } catch (error) {
                throw new Error(formatRedeemError(error));
            }

            const receipt = await publicClient.waitForTransactionReceipt({ hash: transactionHash });
            const redeemLogs = parseEventLogs({ abi: PULSAR_PROTOCOL_ABI, eventName: 'RedeemRequested', logs: receipt.logs });
            const redeemRequested = redeemLogs[0]?.args;
            if (!redeemRequested) {
                throw new Error('RedeemRequested event not found');
            }

            const quantity = (redeemRequested.tokenAmount / BigInt(10 ** 18)).toString();

            await recordRedeemRequest({
                on_chain_id: Number(redeemRequested.requestId),
                ticker: input.ticker,
                token_amount: redeemRequested.tokenAmount.toString(),
                fee_idrx: redeemRequested.feeIdrx.toString(),
                user_address: input.walletAddress,
                attestation_hash: buildAttestationHash(input.ticker, quantity, redeemRequested.feeIdrx),
                tx_hash: transactionHash,
                block_number: Number(receipt.blockNumber),
            });

            return transactionHash;
        },
        onSuccess: async () => {
            await queryClient.invalidateQueries({ queryKey: ['market-stocks'] });
        },
    });
}

export { useRequestRedeem };
