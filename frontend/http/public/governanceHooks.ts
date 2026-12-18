import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import { getPendingGovernance, type PendingGovernanceResponseItem } from './governanceApi';

export interface PendingGovernanceOperation {
    id: string;
    target: string;
    actionLabel: string;
    readyAt: string;
}

const GOVERNANCE_POLL_INTERVAL_MILLISECONDS = 60_000;

function toPendingGovernanceOperation(item: PendingGovernanceResponseItem): PendingGovernanceOperation {
    return {
        id: item.id,
        target: item.target,
        actionLabel: item.action_label,
        readyAt: item.ready_at,
    };
}

function usePendingGovernance(): UseQueryResult<PendingGovernanceOperation[]> {
    return useQuery({
        queryKey: ['public', 'governance', 'pending'],
        queryFn: async () => (await getPendingGovernance()).map(toPendingGovernanceOperation),
        refetchInterval: GOVERNANCE_POLL_INTERVAL_MILLISECONDS,
    });
}

export { usePendingGovernance };
