'use client';

import { useEffect, useState } from 'react';
import { usePendingGovernance, type PendingGovernanceOperation } from '@/http/public/governanceHooks';

const CLOCK_TICK_MILLISECONDS = 30_000;
const MILLISECONDS_PER_MINUTE = 60_000;

const KNOWN_TARGETS: Record<string, string> = {
    [(process.env.NEXT_PUBLIC_PULSAR_PROTOCOL_ADDRESS ?? '').toLowerCase()]: 'PulsarProtocol',
    [(process.env.NEXT_PUBLIC_AGENT_TASK_MANAGER_ADDRESS ?? '').toLowerCase()]: 'AgentTaskManager',
};

function describeTarget(target: string): string {
    return KNOWN_TARGETS[target.toLowerCase()] ?? `${target.slice(0, 6)}…${target.slice(-4)}`;
}

function describeCountdown(readyAt: string, now: number): string {
    const remainingMinutes = Math.ceil((new Date(readyAt).getTime() - now) / MILLISECONDS_PER_MINUTE);
    if (remainingMinutes <= 0) {
        return 'Ready to execute';
    }

    const hours = Math.floor(remainingMinutes / 60);
    const minutes = remainingMinutes % 60;

    return `runs in ${hours}h ${minutes}m`;
}

const GovernanceBanner = () => {
    const { data: operations = [] } = usePendingGovernance();
    const [now, setNow] = useState(() => Date.now());

    useEffect(() => {
        const intervalId = window.setInterval(() => setNow(Date.now()), CLOCK_TICK_MILLISECONDS);

        return () => window.clearInterval(intervalId);
    }, []);

    if (operations.length === 0) {
        return null;
    }

    return (
        <div className="border-b border-[var(--ink)] bg-[var(--canvas-soft)] px-[24px] py-[8px] max-[719px]:px-[16px]">
            {operations.map(operation => (
                <GovernanceLine key={operation.id} operation={operation} now={now} />
            ))}
        </div>
    );
};

const GovernanceLine = ({ operation, now }: { operation: PendingGovernanceOperation; now: number }) => {
    return (
        <div className="mono text-[12px] leading-[22px] text-[var(--ink)]">
            ⏳ Scheduled change: {operation.actionLabel} on {describeTarget(operation.target)} · {describeCountdown(operation.readyAt, now)}
        </div>
    );
};

export { GovernanceBanner };
