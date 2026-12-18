'use client';

import { useState } from 'react';
import type { UseMutationResult } from '@tanstack/react-query';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import {
    recordMintApproval,
    recordMintRejection,
    recordRedeemApproval,
    recordRedeemRejection,
    type CustodianRequest,
} from '@/http/custodian/custodianApi';
import {
    useApproveMint,
    useApproveRedeem,
    useCloseExpiredMint,
    useCloseExpiredRedeem,
    useExecuteMint,
    useExecuteRejectMint,
    useExecuteRedeem,
    useExecuteRejectRedeem,
    useRejectMint,
    useRejectRedeem,
} from '@/http/custodian/contractHooks';
import { PStockMark } from '@/components/ui/PStockMark';
import { AttestorsModal } from './AttestorsModal';
import { requestKey, formatRawToken, formatRawIDR, relativeAge, shortHash } from './utils';

type RequestOutcome = 'approved' | 'rejected' | 'executed';

type RequestMutation = UseMutationResult<`0x${string}`, Error, bigint>;

interface RequestAction {
    mutation: RequestMutation;
    outcome: RequestOutcome;
    pendingTitle: string;
    successTitle: string;
    failureTitle: string;
    successDescription: string;
    record?: (onChainId: number, transactionHash: string) => Promise<unknown>;
}

interface RequestQueueProps {
    requests: CustodianRequest[];
    isLoading: boolean;
    currentAddress?: string;
}

interface RequestActionsProps {
    request: CustodianRequest;
    now: number;
    currentAddress?: string;
    run: (request: CustodianRequest, action: RequestAction) => Promise<void>;
    actions: Record<string, RequestAction>;
}

const THRESHOLD = 3;
const PROPOSAL_LIFETIME_MS = 7 * 24 * 60 * 60 * 1000;

const QUEUE_GRID = 'grid grid-cols-[32px_1fr_1fr_1fr_1fr_1fr_1fr_minmax(max-content,2fr)] gap-[12px]';
const ACTION_BASE = 'cursor-pointer appearance-none whitespace-nowrap text-[12px] font-[600] disabled:cursor-not-allowed';
const OUTLINE_BUTTON = `${ACTION_BASE} border border-[var(--ink)] bg-[var(--putih)] px-[12px] py-[6px] text-[var(--ink)]`;
const APPROVE_BUTTON = `${ACTION_BASE} border-0 bg-[var(--ink)] px-[14px] py-[7px] text-[var(--putih)] shadow-[0_3px_0_-1px_#fff,0_4px_0_-1px_#16110e]`;
const EXECUTE_MERAH = `${ACTION_BASE} border-0 bg-[var(--merah)] px-[14px] py-[7px] text-[var(--putih)] shadow-[0_3px_0_-1px_#fff,0_4px_0_-1px_#9a0c24]`;

const RequestQueue = ({ requests, isLoading, currentAddress }: RequestQueueProps) => {
    const [completedRequests, setCompletedRequests] = useState<Record<string, RequestOutcome>>({});
    const [activeRequest, setActiveRequest] = useState<CustodianRequest | null>(null);
    const [now] = useState(() => Date.now());
    const queryClient = useQueryClient();

    const actions: Record<string, RequestAction> = {
        approveMint: { mutation: useApproveMint(), outcome: 'approved', pendingTitle: 'Approving mint', successTitle: 'Mint approved', failureTitle: 'Mint approval failed', successDescription: 'recorded', record: recordMintApproval },
        rejectMint: { mutation: useRejectMint(), outcome: 'rejected', pendingTitle: 'Rejecting mint', successTitle: 'Mint rejected', failureTitle: 'Mint rejection failed', successDescription: 'recorded', record: recordMintRejection },
        executeMint: { mutation: useExecuteMint(), outcome: 'executed', pendingTitle: 'Executing mint', successTitle: 'Mint executed', failureTitle: 'Execute failed', successDescription: 'tokens minted' },
        closeExpiredMint: { mutation: useCloseExpiredMint(), outcome: 'rejected', pendingTitle: 'Closing expired mint', successTitle: 'Expired mint closed', failureTitle: 'Close failed', successDescription: 'ticker freed' },
        executeRejectMint: { mutation: useExecuteRejectMint(), outcome: 'rejected', pendingTitle: 'Cancelling mint', successTitle: 'Mint cancelled', failureTitle: 'Cancel failed', successDescription: 'proposal rejected' },
        approveRedeem: { mutation: useApproveRedeem(), outcome: 'approved', pendingTitle: 'Approving redeem', successTitle: 'Redeem approved', failureTitle: 'Redeem approval failed', successDescription: 'recorded', record: recordRedeemApproval },
        rejectRedeem: { mutation: useRejectRedeem(), outcome: 'rejected', pendingTitle: 'Rejecting redeem', successTitle: 'Redeem rejected', failureTitle: 'Redeem rejection failed', successDescription: 'recorded', record: recordRedeemRejection },
        executeRedeem: { mutation: useExecuteRedeem(), outcome: 'executed', pendingTitle: 'Executing redeem', successTitle: 'Redeem executed', failureTitle: 'Execute redeem failed', successDescription: 'tokens burned' },
        executeRejectRedeem: { mutation: useExecuteRejectRedeem(), outcome: 'rejected', pendingTitle: 'Rejecting redeem', successTitle: 'Redeem rejected', failureTitle: 'Reject execution failed', successDescription: 'tokens returned' },
        closeExpiredRedeem: { mutation: useCloseExpiredRedeem(), outcome: 'rejected', pendingTitle: 'Closing expired redeem', successTitle: 'Expired redeem closed', failureTitle: 'Close failed', successDescription: 'tokens returned' },
    };

    async function run(request: CustodianRequest, action: RequestAction) {
        const toastId = toast.loading(`${action.pendingTitle} REQ-${request.on_chain_id}…`, { description: 'Sign tx in wallet' });

        try {
            const transactionHash = await action.mutation.mutateAsync(BigInt(request.on_chain_id));
            if (action.record) {
                await action.record(request.on_chain_id, transactionHash);
            }

            setCompletedRequests(previousRequests => ({ ...previousRequests, [requestKey(request)]: action.outcome }));
            await queryClient.invalidateQueries({ queryKey: ['custodian'] });
            toast.success(action.successTitle, { id: toastId, description: `${shortHash(transactionHash)} · ${action.successDescription}`, duration: 4000 });
        } catch (error: unknown) {
            toast.error(action.failureTitle, { id: toastId, description: (error instanceof Error ? error.message : 'Transaction failed').slice(0, 120) });
        }
    }

    return (
        <>
            {activeRequest && <AttestorsModal request={activeRequest} onClose={() => setActiveRequest(null)} />}
            <div className="paper-stack mt-[16px] overflow-x-auto px-[clamp(12px,2vw,20px)]">
                <div className="min-w-[980px]">
                    <div className={`${QUEUE_GRID} border-b border-[var(--ink)] py-[12px] text-[10px] font-[600] uppercase leading-[normal] tracking-[0.14em] text-[var(--body)]`}>
                        {['', 'ID', 'Type', 'Asset', 'Quantity', 'IDR notional', 'Waited', ''].map((heading, columnIndex) => (
                            <span key={columnIndex} className={columnIndex >= 4 && columnIndex <= 6 ? 'text-right' : 'text-left'}>{heading}</span>
                        ))}
                    </div>

                    {isLoading && <EmptyRow text="Loading custodian requests…" />}

                    {!isLoading && requests.length === 0 && <EmptyRow text="No pending mint or redeem requests" />}

                    {requests.map(request => {
                        const outcome = completedRequests[requestKey(request)];
                        const isMint = request.kind === 'mint';

                        return (
                            <div key={requestKey(request)} className={`${QUEUE_GRID} items-center border-b border-[var(--hairline)] py-[14px] transition-opacity duration-300 ${outcome ? 'opacity-[0.55]' : 'opacity-100'}`}>
                                <span className={`grid h-[32px] w-[32px] place-items-center text-[var(--putih)] ${isMint ? 'bg-[var(--merah)] shadow-[2px_2px_0_#e8b4bd]' : 'bg-[var(--ink)] shadow-[2px_2px_0_#bcb2a3]'}`}>
                                    {isMint ? '↑' : '↓'}
                                </span>
                                <span className="mono text-[13px] leading-[normal]">REQ-{request.on_chain_id}</span>
                                <span className={`text-[11px] font-[700] uppercase leading-[normal] tracking-[0.06em] ${isMint ? 'text-[var(--merah)]' : 'text-[var(--ink)]'}`}>{request.kind} · {request.source}</span>
                                <span className="flex items-center gap-[8px]"><PStockMark ticker={request.ticker} size={22} /><span className="text-[13px] font-[600]">{request.ticker}</span></span>
                                <span className="mono text-right text-[13px] leading-[normal]">{formatRawToken(request.token_amount)}</span>
                                <span className="mono text-right text-[13px] leading-[normal]">{request.idrx_amount ? formatRawIDR(request.idrx_amount) : '—'}</span>
                                <span className="mono text-right text-[12px] leading-[normal] text-[var(--body)]">{relativeAge(request.created_at)}</span>
                                <span className="flex items-center justify-end gap-[8px]">
                                    {(request.attestors?.length ?? 0) > 0 && (
                                        <button
                                            onClick={() => setActiveRequest(request)}
                                            className="inline-flex cursor-pointer items-center gap-[5px] whitespace-nowrap border border-[var(--hairline-strong)] bg-[var(--putih)] px-[10px] py-[5px] text-[11px] font-[600] text-[var(--body)] [font-family:var(--font-inter,_Inter,_sans-serif)] hover:border-[var(--ink)] hover:text-[var(--ink)]"
                                        >
                                            <span className="h-[6px] w-[6px] rounded-full bg-[var(--merah)]" />
                                            {request.attestors?.length ?? 0}/5
                                        </button>
                                    )}

                                    {!outcome && <RequestActions request={request} now={now} currentAddress={currentAddress} run={run} actions={actions} />}

                                    {outcome && <OutcomeStamp outcome={outcome} isMint={isMint} />}
                                </span>
                            </div>
                        );
                    })}
                </div>
            </div>
        </>
    );
};

const RequestActions = ({ request, now, currentAddress, run, actions }: RequestActionsProps) => {
    const isMint = request.kind === 'mint';
    const wallet = currentAddress?.toLowerCase();
    const isRequester = Boolean(wallet) && request.requester_address?.toLowerCase() === wallet;
    const isAttestor = Boolean(wallet) && (request.attestors ?? []).some(attestor => attestor.wallet_address.toLowerCase() === wallet);
    const hasVoted = isAttestor || (isMint && isRequester);
    const canExecute = request.approval_count >= THRESHOLD;
    const canCancel = request.reject_count >= THRESHOLD;
    const isExpired = now - new Date(request.created_at).getTime() > PROPOSAL_LIFETIME_MS;

    if (isExpired) {
        return (
            <button className={OUTLINE_BUTTON} onClick={() => run(request, isMint ? actions.closeExpiredMint : actions.closeExpiredRedeem)}>
                Close expired
            </button>
        );
    }

    if (canExecute && isMint) {
        return (
            <span className="flex flex-col items-end gap-[4px]">
                <button className={EXECUTE_MERAH} onClick={() => run(request, actions.executeMint)}>
                    Execute Mint
                </button>
                <span className="whitespace-nowrap text-[11px] text-[var(--body)]">Unused IDRX or stock returns to your wallet.</span>
            </span>
        );
    }

    if (canExecute) {
        return (
            <button className={APPROVE_BUTTON} onClick={() => run(request, actions.executeRedeem)}>
                Execute Redeem
            </button>
        );
    }

    if (canCancel) {
        return (
            <button className={OUTLINE_BUTTON} onClick={() => run(request, isMint ? actions.executeRejectMint : actions.executeRejectRedeem)}>
                {isMint ? 'Cancel Mint' : 'Cancel Redeem'}
            </button>
        );
    }

    if (hasVoted) {
        return (
            <div className="flex items-center gap-[8px]">
                <span className="mono whitespace-nowrap text-[11px] text-[var(--body)]">{request.approval_count}/{THRESHOLD} approve · {request.reject_count}/{THRESHOLD} reject</span>
                <button className={`${OUTLINE_BUTTON} !border-[var(--hairline)] opacity-40`} disabled>Voted</button>
            </div>
        );
    }

    return (
        <>
            <button className={OUTLINE_BUTTON} onClick={() => run(request, isMint ? actions.rejectMint : actions.rejectRedeem)}>Reject</button>
            <button className={APPROVE_BUTTON} onClick={() => run(request, isMint ? actions.approveMint : actions.approveRedeem)}>Approve</button>
        </>
    );
};

const OutcomeStamp = ({ outcome, isMint }: { outcome: RequestOutcome; isMint: boolean }) => {
    const executedLabel = isMint ? 'Executed · tokens minted' : 'Executed · tokens burned';
    const label = outcome === 'executed' ? executedLabel : outcome === 'approved' ? 'Approved' : 'Rejected';

    return (
        <span className={`-rotate-3 border px-[8px] py-[4px] text-[10px] font-[700] uppercase leading-[normal] tracking-[0.14em] ${outcome === 'rejected' ? 'border-[var(--negative)] text-[var(--negative)]' : 'border-[var(--positive)] text-[var(--positive)]'}`}>
            {label}
        </span>
    );
};

const EmptyRow = ({ text }: { text: string }) => {
    return (
        <div className="border-b border-[var(--hairline)] py-[18px] text-[13px] text-[var(--body)]">
            {text}
        </div>
    );
};

export { RequestQueue };
