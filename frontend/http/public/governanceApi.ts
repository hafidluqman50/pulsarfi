import client from '@/http/client';

export interface PendingGovernanceResponseItem {
    id: string;
    operation_id: string;
    call_index: number;
    target: string;
    action_label: string;
    ready_at: string;
    status: 'scheduled';
}

export async function getPendingGovernance(): Promise<PendingGovernanceResponseItem[]> {
    const response = await client.get('/public/governance/pending');

    return Array.isArray(response.data?.data) ? response.data.data : [];
}
