'use client';

import { useCustodianFeePanel } from '@/http/custodian/contractHooks';
import { fmtIDRX } from '@/lib/data';

const BASIS_POINTS = BigInt(10_000);
const TRADE_FEE_TREASURY_SHARE_BASIS_POINTS = BigInt(3_000);
const LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS = BigInt(2_000);
const IDRX_DECIMALS_DIVISOR = 100;

function formatRawIdrx(amount: bigint): string {
    return fmtIDRX(Number(amount) / IDRX_DECIMALS_DIVISOR, 2);
}

const FeePanel = () => {
    const feePanel = useCustodianFeePanel();

    const tradeCustodianPot = feePanel.tradeFees - feePanel.tradeFees * TRADE_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS;
    const liquidityCustodianPot = feePanel.liquidityFees - feePanel.liquidityFees * LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS + feePanel.carriedLiquidityFees;
    const liquidityShare = feePanel.totalActivityPoints > BigInt(0)
        ? liquidityCustodianPot * feePanel.activityPoints / feePanel.totalActivityPoints
        : BigInt(0);
    const activityPercent = feePanel.totalActivityPoints > BigInt(0)
        ? Number(feePanel.activityPoints * BigInt(100) / feePanel.totalActivityPoints)
        : 0;

    if (feePanel.isLoading) {
        return <FeePanelSkeleton />;
    }

    return (
        <div className="paper-stack mt-[16px] flex flex-col gap-[10px] p-[20px]">
            <FeeRow label="Fees this period" value={`Trade ${formatRawIdrx(feePanel.tradeFees)} · LP ${formatRawIdrx(feePanel.liquidityFees)}`} />
            <FeeRow label="Your activity points" value={`${feePanel.activityPoints.toString()} of ${feePanel.totalActivityPoints.toString()} (${activityPercent}%)`} />
            <FeeRow label="Your estimated share" value={`Trade ${formatRawIdrx(tradeCustodianPot)} split equally · LP ${formatRawIdrx(liquidityShare)}`} />
            <FeeRow label="Carried LP fees" value={formatRawIdrx(feePanel.carriedLiquidityFees)} />
            <span className="mt-[6px] text-[11px] text-[var(--body)]">Distributed by the admin Safe.</span>
        </div>
    );
};

const FeeRow = ({ label, value }: { label: string; value: string }) => {
    return (
        <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
            <span className="text-[13px] text-[var(--body)]">{label}</span>
            <span className="mono text-right text-[13px]">{value}</span>
        </div>
    );
};

const FeePanelSkeleton = () => {
    return (
        <div className="paper-stack mt-[16px] flex flex-col gap-[10px] p-[20px]">
            <div className="h-[20px] w-full bg-[var(--hairline)]" />
            <div className="h-[20px] w-[80%] bg-[var(--hairline)]" />
            <div className="h-[20px] w-[60%] bg-[var(--hairline)]" />
        </div>
    );
};

export { FeePanel };
