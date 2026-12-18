import client from '@/http/client';

export interface AgentTask {
    id: number;
    wallet_address: string;
    source_message_id: number | null;
    raw_prompt: string | null;
    is_actionable: boolean;
    status: string;
    summary: string | null;
    trigger_description: string | null;
    on_chain_task_id: number | null;
    armed_at: string | null;
    paused: boolean;
    paused_at: string | null;
    created_at: string;
    updated_at: string;
    executed_at: string | null;
}

export interface AgentSubTask {
    id: number;
    task_id: number;
    step_order: number;
    agent: string;
    step_name: string;
    label: string | null;
    status: string;
    reasoning: string;
    output: string | null;
    prev_decision_hash: string;
    decision_hash: string;
    recorded_on_chain: boolean;
    on_chain_tx_hash: string | null;
    created_at: string;
}

export interface AgentTrade {
    id: number;
    task_id: number;
    sub_task_id: number;
    on_chain_trade_id: number | null;
    tx_hash: string | null;
    ticker: string;
    side: 'buy' | 'sell';
    amount: string;
    summary: string;
    executed_at: string;
}

export interface ArmTaskResult {
    on_chain_task_id: number;
    token_address?: string;
    total_budget?: string;
}

export async function listTasks(): Promise<AgentTask[]> {
    const response = await client.get('/agent/tasks');
    return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function getActivity(): Promise<AgentSubTask[]> {
    const response = await client.get('/agent/activity');
    return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function getTaskReasoning(taskId: number): Promise<AgentSubTask[]> {
    const response = await client.get(`/agent/tasks/${taskId}/reasoning`);
    return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function getTaskTrades(taskId: number): Promise<AgentTrade[]> {
    const response = await client.get(`/agent/tasks/${taskId}/trades`);
    return Array.isArray(response.data?.data) ? response.data.data : [];
}

export interface ArmTaskParams {
    totalBudget: string;
    durationSec: number;
    tokenAddress?: string;
    maxAmountPerTrade?: string;
    cooldownInterval?: number;
    isRecurring?: boolean;
    side: 'buy' | 'sell';
    ticker: string;
    ownerSignature: string;
    signatureDeadline: number;
}

export async function armTask(taskId: number, params: ArmTaskParams): Promise<ArmTaskResult> {
    const response = await client.post(`/agent/tasks/${taskId}/arm`, {
        total_budget: params.totalBudget,
        duration_sec: params.durationSec,
        token_address: params.tokenAddress,
        max_amount_per_trade: params.maxAmountPerTrade,
        cooldown_interval: params.cooldownInterval,
        is_recurring: params.isRecurring,
        side: params.side,
        ticker: params.ticker,
        owner_signature: params.ownerSignature,
        signature_deadline: params.signatureDeadline,
    });

    return response.data.data;
}

export async function settleHorizonTask(taskId: number, policy: 'leave_open' | 'close_position'): Promise<void> {
    await client.post(`/agent/tasks/${taskId}/horizon`, { policy });
}

export async function disarmTask(taskId: number): Promise<void> {
    await client.post(`/agent/tasks/${taskId}/disarm`);
}

export async function pauseTask(taskId: number): Promise<void> {
    await client.post(`/agent/tasks/${taskId}/pause`);
}

export async function resumeTask(taskId: number): Promise<void> {
    await client.post(`/agent/tasks/${taskId}/resume`);
}

export interface ExecuteTaskResult {
    task_id: number;
    status: string;
    reply: string;
    trades?: AgentTrade[];
}

export async function executeTask(taskId: number): Promise<ExecuteTaskResult> {
    const response = await client.post(`/agent/tasks/${taskId}/execute`);

    return response.data.data;
}

