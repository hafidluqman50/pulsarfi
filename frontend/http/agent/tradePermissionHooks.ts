import { keccak256, toBytes, type Address, type Hex } from 'viem';
import { useAccount, usePublicClient, useSignTypedData } from 'wagmi';
import { AGENT_TASK_MANAGER_ABI } from '@/lib/abi/agent_task_manager_abi';
import { useEnsureAppChain } from '@/lib/useEnsureAppChain';
import { appChainId } from '@/lib/wagmi';

export interface TradePermissionTerms {
    onChainTaskId: number;
    side: 'buy' | 'sell';
    ticker: string;
    totalBudget: bigint;
    durationSeconds: number;
    maxAmountPerTrade: bigint;
    cooldownInterval: number;
}

export interface SignedTradePermission {
    ownerSignature: Hex;
    signatureDeadline: number;
}

const SIGNATURE_LIFETIME_SECONDS = 15 * 60;

const TRADE_PERMISSION_TYPES = {
    TradePermission: [
        { name: 'taskId', type: 'uint256' },
        { name: 'side', type: 'uint8' },
        { name: 'tickerHash', type: 'bytes32' },
        { name: 'totalBudget', type: 'uint256' },
        { name: 'duration', type: 'uint256' },
        { name: 'maxAmountPerTrade', type: 'uint256' },
        { name: 'cooldownInterval', type: 'uint256' },
        { name: 'nonce', type: 'uint256' },
        { name: 'deadline', type: 'uint256' },
    ],
} as const;

function useSignTradePermission() {
    const { address } = useAccount();
    const publicClient = usePublicClient();
    const { signTypedDataAsync } = useSignTypedData();
    const ensureAppChain = useEnsureAppChain();
    const managerAddress = process.env.NEXT_PUBLIC_AGENT_TASK_MANAGER_ADDRESS as Address | undefined;

    return async (terms: TradePermissionTerms): Promise<SignedTradePermission> => {
        if (!publicClient) {
            throw new Error('Public client not ready');
        }

        if (!address) {
            throw new Error('Wallet not connected');
        }

        if (!managerAddress) {
            throw new Error('Agent task manager address is not configured');
        }

        if (!terms.ticker) {
            throw new Error('The trade ticker is not known yet, so the permission cannot be signed');
        }

        await ensureAppChain();

        const nonce = await publicClient.readContract({
            address: managerAddress,
            abi: AGENT_TASK_MANAGER_ABI,
            functionName: 'nonces',
            args: [address],
        });
        const signatureDeadline = Math.floor(Date.now() / 1000) + SIGNATURE_LIFETIME_SECONDS;

        const ownerSignature = await signTypedDataAsync({
            domain: { name: 'PulsarFi AgentTaskManager', version: '1', chainId: appChainId, verifyingContract: managerAddress },
            types: TRADE_PERMISSION_TYPES,
            primaryType: 'TradePermission',
            message: {
                taskId: BigInt(terms.onChainTaskId),
                side: terms.side === 'sell' ? 1 : 0,
                tickerHash: keccak256(toBytes(terms.ticker)),
                totalBudget: terms.totalBudget,
                duration: BigInt(terms.durationSeconds),
                maxAmountPerTrade: terms.maxAmountPerTrade,
                cooldownInterval: BigInt(terms.cooldownInterval),
                nonce,
                deadline: BigInt(signatureDeadline),
            },
        });

        return { ownerSignature, signatureDeadline };
    };
}

export { useSignTradePermission };
