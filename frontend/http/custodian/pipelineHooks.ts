import { useEffect, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { parseEventLogs } from 'viem';
import { usePublicClient } from 'wagmi';
import { type LogLine, currentTimestamp } from '@/lib/terminal';
import { PULSAR_PROTOCOL_ABI } from '@/lib/abi/pulsar_protocol_abi';
import { buildAttestationHash, buildMintSqrtPrices, useRequestMint } from './contractHooks';
import { recordMintRequest } from './custodianApi';

export interface MintPipelineParams {
    ticker: string;
    stockName: string;
    idxTicker: string;
    quantity: string;
    idrTotal: number;
}

function useTerminalLog() {
    const [log, setLog] = useState<LogLine[]>([]);

    useEffect(() => {
        const timeoutId = window.setTimeout(() => {
            setLog([{ timestamp: currentTimestamp(), level: 'INFO', text: '[ready] awaiting operator command…' }]);
        }, 0);

        return () => window.clearTimeout(timeoutId);
    }, []);

    function appendLog(line: Omit<LogLine, 'timestamp'>) {
        setLog(previousLog => [...previousLog, { timestamp: currentTimestamp(), ...line }]);
    }

    return { log, appendLog };
}

function useMintPipeline(appendLog: (line: Omit<LogLine, 'timestamp'>) => void) {
    const [running, setRunning] = useState(false);
    const { mutateAsync: requestMint, isPending } = useRequestMint();
    const publicClient = usePublicClient();
    const queryClient = useQueryClient();

    async function run(params: MintPipelineParams) {
        const { ticker, stockName, idxTicker, quantity, idrTotal } = params;
        setRunning(true);

        const toastId = toast.loading('Submitting mint request…', { description: 'Sign tx in your wallet' });

        try {
            if (!publicClient) {
                throw new Error('Public client not ready');
            }

            const tokenAmount = BigInt(quantity) * BigInt(10 ** 18);
            const idrxAmount = BigInt(Math.round(idrTotal)) * BigInt(100);
            const attestationHash = buildAttestationHash(ticker, quantity, idrxAmount);
            const sqrtPrices = buildMintSqrtPrices(idrxAmount, tokenAmount);
            appendLog({ level: 'INFO', text: `[bridge] attestation ${attestationHash.slice(0, 10)}…${attestationHash.slice(-6)} · dest=liquidity_pool` });

            const transactionHash = await requestMint({ ticker, stockName, idxTicker, tokenAmount, idrxAmount, attestationHash, ...sqrtPrices });

            appendLog({ level: 'OK', text: `[evm] requestMint() → tx ${transactionHash.slice(0, 10)}…${transactionHash.slice(-6)} submitted` });
            toast.loading('Waiting for confirmation…', { id: toastId, description: 'Recording proposal after receipt' });

            const receipt = await publicClient.waitForTransactionReceipt({ hash: transactionHash });
            const mintLogs = parseEventLogs({ abi: PULSAR_PROTOCOL_ABI, eventName: 'MintRequested', logs: receipt.logs });
            const proposalId = Number(mintLogs[0]?.args.proposalId);
            if (!Number.isFinite(proposalId)) {
                throw new Error('MintRequested event not found');
            }

            await recordMintRequest({
                on_chain_id: proposalId,
                ticker,
                token_amount: tokenAmount.toString(),
                idrx_amount: idrxAmount.toString(),
                attestation_hash: attestationHash,
                destination: 'liquidity_pool',
                tx_hash: transactionHash,
            });
            await queryClient.invalidateQueries({ queryKey: ['custodian'] });
            await queryClient.invalidateQueries({ queryKey: ['public', 'reserves'] });

            appendLog({ level: 'INFO', text: `[backend] mint proposal recorded · proposal=${proposalId}` });
            appendLog({ level: 'INFO', text: '[multisig] proposal created · awaiting 2 more custodian approvals (threshold 3/5)' });
            toast.success('Mint proposal submitted', { id: toastId, description: `Proposal #${proposalId} recorded · 2 more approvals needed`, duration: 4500 });
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : 'Transaction rejected';
            appendLog({ level: 'ERR', text: `[evm] requestMint failed · ${message.slice(0, 80)}` });
            toast.error('Mint failed', { id: toastId, description: message.slice(0, 100) });
        }

        setRunning(false);
    }

    return { run, running, isPending };
}

export { useMintPipeline, useTerminalLog };
