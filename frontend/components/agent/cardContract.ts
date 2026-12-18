export type CardPreset = {
    label: string;
    value: string;
};

export type CardStep = {
    n: string;
    call: string;
    detail: string;
};

export type CardButtonLabels = {
    ready: string;
    arming: string;
    approving: string;
    submitting_approve?: string;
    signing_permission?: string;
    executing: string;
    executed: string;
    connect_wallet: string;
    enter_budget: string;
    acknowledge_required: string;
};

export type CardFootnotes = {
    signatures_needed: string;
    executed_success: string;
    execution_failed: string;
};

export type CardNeedsInput = {
    title?: string;
    notice: string;
    placeholder: string;
    button: string;
    sending_button?: string;
    cancel_button?: string;
    cancelled_title?: string;
    cancelled_desc?: string;
};

export type CardLedger = {
    armed_title: string;
    executed_title: string;
    paused_title: string;
    paused_desc: string;
    disarmed_title: string;
    disarmed_desc: string;
    executed_desc: string;
    toggle_show: string;
    toggle_hide: string;
    trades_header: string;
    no_trades_yet: string;
    multi_trade_notice: string;
    disarm_notice: string;
    resume_button: string;
    pause_button: string;
    disarm_button: string;
};

export type CardContract = {
    task_badge: string;
    subtask_unit: string;
    header_description: string;
    genesis_label: string;
    arm_title_ready: string;
    arm_title_armed: string;
    arm_description: string;
    no_trade_description: string;
    budget_label: string;
    budget_placeholder: string;
    preset_label: string;
    presets: CardPreset[];
    steps: CardStep[];
    disclaimer: string;
    button_labels: CardButtonLabels;
    footnotes: CardFootnotes;
    needs_input: CardNeedsInput;
    status_labels: Record<string, string>;
    ledger: CardLedger;

    shape_badge?: string;
    guardrail_label?: string;
    guardrail_hide_label?: string;
    recurring_label?: string;
    max_per_trade_label?: string;
    max_per_trade_placeholder?: string;
    cooldown_label?: string;
    cooldown_none_option?: string;
    cooldown_1h_option?: string;
    cooldown_4h_option?: string;
    cooldown_1d_option?: string;
    cooldown_1w_option?: string;
    horizon_label?: string;
    horizon_notice?: string;
    sell_budget_label?: string;
    sell_budget_placeholder?: string;
    sell_arm_description?: string;
    sell_presets?: CardPreset[];
};

const DEFAULT_CARD_CONTRACT: CardContract = {
    task_badge: 'Task T-{id}',
    subtask_unit: 'sub task',
    header_description:
        'This entire card is one Task. Each numbered row is a Sub Task: a single step executed by an agent with its own reasoning and verification hash. Expand a row to inspect output details.',
    genesis_label: 'genesis {hash} · keccak256(task_id, trigger, owner)',
    arm_title_ready: 'Confirm and Arm Transaction',
    arm_title_armed: 'Transaction Ready & Armed',
    arm_description:
        'Your IDRX tokens never leave your wallet. You are granting an allowance limit that the smart contract pulls upon execution, strictly capped, and revokable at any time.',
    no_trade_description:
        'This Task does not contain an on-chain trade — arming only records your request and reasoning proofs on-chain.',
    budget_label: 'Maximum Budget Cap (IDRX)',
    budget_placeholder: 'e.g. 1,000,000',
    preset_label: 'Quick Presets:',
    presets: [
        { label: '100 Rb', value: '100000' },
        { label: '500 Rb', value: '500000' },
        { label: '1 Jt', value: '1000000' },
        { label: '5 Jt', value: '5000000' },
        { label: '10 Jt', value: '10000000' },
        { label: '20 Jt', value: '20000000' },
    ],
    steps: [
        { n: '01', call: 'createTask + grantTradePermission', detail: 'Records Task hash commitment on-chain, signed by Quasar operator.' },
        { n: '02', call: 'approve(IDRX)', detail: 'Your wallet approves the allowance limit pulled by the contract upon execution.' },
        { n: '03', call: 'comet.executeTrade', detail: 'Comet analyzes live spot price and executes swap on Uniswap V4.' },
    ],
    disclaimer:
        'I understand this is the only confirmation requested. Once armed, Comet acts within this limit autonomously until I cancel this Task — and I retain full control at all times.',
    button_labels: {
        ready: 'Arm & Execute Transaction',
        arming: '1/3: Recording Task permission on-chain…',
        approving: '2/3: Awaiting allowance signature in MetaMask…',
        submitting_approve: '2/3: On-chain submitted. Waiting for block confirmation…',
        signing_permission: '1/3: Sign trade permission in your wallet (no gas)…',
        executing: '3/3: On-chain confirmed. Processing execution on server (Comet)…',
        executed: 'Transaction Successfully Executed',
        connect_wallet: 'Connect Wallet First',
        enter_budget: 'Enter a Valid IDRX Budget',
        acknowledge_required: 'Check confirmation above to proceed',
    },
    footnotes: {
        signatures_needed:
            'Signatures: on-chain Task permission, then ERC20 allowance. Afterwards, Comet immediately executes on Uniswap V4.',
        executed_success: 'Transaction successfully executed on Uniswap V4!',
        execution_failed: 'Order could not be executed on-chain. Comet sent the details to the chat message above.',
    },
    needs_input: {
        title: 'Additional Information Required',
        notice:
            'This Sub Task has status needs_input. Parameters cannot be guessed — execution cannot be armed while required information is missing.',
        placeholder: 'Your answer',
        button: 'Send answer',
        sending_button: 'Sending answer…',
        cancel_button: 'Cancel',
        cancelled_title: 'Questions Cancelled',
        cancelled_desc: 'Questionnaire cancelled by user.',
    },
    status_labels: {
        done: 'DONE',
        completed: 'DONE',
        needs_input: 'NEEDS INPUT',
        running: 'RUNNING',
        failed: 'FAILED',
        error: 'FAILED',
    },
    ledger: {
        armed_title: 'Armed · Task T-{id} · on-chain #{onChainTaskId}',
        executed_title: 'Executed · Task T-{id} · on-chain #{onChainTaskId}',
        paused_title: 'Loop Paused by You',
        paused_desc:
            'Evaluation temporarily paused. Market data is still tracked, but no decisions are processed until you resume. This Task keeps its signature — this is a temporary pause, not a cancellation.',
        disarmed_title: 'Disarmed · Task T-{id}',
        disarmed_desc:
            'On-chain Task has been cancelled and allowance reset to zero. Agent autonomy ends with your signature — no funds are held beyond already settled executions.',
        executed_desc:
            'Transaction has finished executing on-chain. To open or close a new position, please start a new Task via chat.',
        toggle_show: 'show',
        toggle_hide: 'hide',
        trades_header: 'On-chain Task #{onChainTaskId} · {count} trade(s)',
        no_trades_yet: 'No trades yet.',
        multi_trade_notice:
            'One on-chain Task ID can shelter multiple trades. #{onChainTaskId} remains identical for the life of the Task; each fill emits its own TradeExecuted event with its own transaction hash.',
        disarm_notice:
            'Disarm cancels on-chain Task #{onChainTaskId} and resets allowance to zero. This is your personal safety switch.',
        resume_button: 'Resume',
        pause_button: 'Pause',
        disarm_button: 'Disarm',
    },
    shape_badge: 'Trading Plan',
    guardrail_label: 'DCA & Transaction Limits (Optional)',
    guardrail_hide_label: 'Hide Guardrail & DCA Options',
    recurring_label: 'Recurring Execution (DCA)',
    max_per_trade_label: 'Max per Trade ({token})',
    max_per_trade_placeholder: 'Unlimited (entire budget)',
    cooldown_label: 'Cooldown Between Trades',
    cooldown_none_option: 'No Cooldown (All at once)',
    cooldown_1h_option: '1 Hour',
    cooldown_4h_option: '4 Hours',
    cooldown_1d_option: '1 Day (24 Hours)',
    cooldown_1w_option: '7 Days (1 Week)',
    horizon_label: 'Holding Horizon',
    horizon_notice: 'Proactive Alert: You will be notified 24 hours prior to horizon expiry to decide whether to exit or hold.',
    sell_budget_label: 'Stock Sale Quantity Limit ({token})',
    sell_budget_placeholder: 'e.g. 10',
    sell_arm_description: 'Your stock tokens never leave your wallet before execution occurs. You are granting an allowance limit that the smart contract pulls upon execution, strictly capped, and revokable at any time.',
    sell_presets: [
        { label: '1 Token', value: '1' },
        { label: '5 Tokens', value: '5' },
        { label: '10 Tokens', value: '10' },
        { label: '50 Tokens', value: '50' },
        { label: '100 Tokens', value: '100' },
    ],
};

export function parseCardContract(task?: { trigger_description?: string | null } | null): CardContract {
    if (!task?.trigger_description) {
        return DEFAULT_CARD_CONTRACT;
    }

    try {
        const parsed = JSON.parse(task.trigger_description);
        if (!parsed || typeof parsed !== 'object') {
            return DEFAULT_CARD_CONTRACT;
        }

        const card = parsed.card;
        if (!card || typeof card !== 'object') {
            return DEFAULT_CARD_CONTRACT;
        }

        return {
            task_badge: card.task_badge || DEFAULT_CARD_CONTRACT.task_badge,
            subtask_unit: card.subtask_unit || DEFAULT_CARD_CONTRACT.subtask_unit,
            header_description: card.header_description || DEFAULT_CARD_CONTRACT.header_description,
            genesis_label: card.genesis_label || DEFAULT_CARD_CONTRACT.genesis_label,
            arm_title_ready: card.arm_title_ready || DEFAULT_CARD_CONTRACT.arm_title_ready,
            arm_title_armed: card.arm_title_armed || DEFAULT_CARD_CONTRACT.arm_title_armed,
            arm_description: card.arm_description || DEFAULT_CARD_CONTRACT.arm_description,
            no_trade_description: card.no_trade_description || DEFAULT_CARD_CONTRACT.no_trade_description,
            budget_label: card.budget_label || DEFAULT_CARD_CONTRACT.budget_label,
            budget_placeholder: card.budget_placeholder || DEFAULT_CARD_CONTRACT.budget_placeholder,
            preset_label: card.preset_label || DEFAULT_CARD_CONTRACT.preset_label,
            presets: Array.isArray(card.presets) && card.presets.length > 0 ? card.presets : DEFAULT_CARD_CONTRACT.presets,
            steps: Array.isArray(card.steps) && card.steps.length > 0 ? card.steps : DEFAULT_CARD_CONTRACT.steps,
            disclaimer: card.disclaimer || DEFAULT_CARD_CONTRACT.disclaimer,
            button_labels: {
                ...DEFAULT_CARD_CONTRACT.button_labels,
                ...(card.button_labels || {}),
            },
            footnotes: {
                ...DEFAULT_CARD_CONTRACT.footnotes,
                ...(card.footnotes || {}),
            },
            needs_input: {
                ...DEFAULT_CARD_CONTRACT.needs_input,
                ...(card.needs_input || {}),
            },
            status_labels: {
                ...DEFAULT_CARD_CONTRACT.status_labels,
                ...(card.status_labels || {}),
            },
            ledger: {
                ...DEFAULT_CARD_CONTRACT.ledger,
                ...(card.ledger || {}),
            },
            shape_badge: card.shape_badge || DEFAULT_CARD_CONTRACT.shape_badge,
            guardrail_label: card.guardrail_label || DEFAULT_CARD_CONTRACT.guardrail_label,
            guardrail_hide_label: card.guardrail_hide_label || DEFAULT_CARD_CONTRACT.guardrail_hide_label,
            recurring_label: card.recurring_label || DEFAULT_CARD_CONTRACT.recurring_label,
            max_per_trade_label: card.max_per_trade_label || DEFAULT_CARD_CONTRACT.max_per_trade_label,
            max_per_trade_placeholder: card.max_per_trade_placeholder || DEFAULT_CARD_CONTRACT.max_per_trade_placeholder,
            cooldown_label: card.cooldown_label || DEFAULT_CARD_CONTRACT.cooldown_label,
            cooldown_none_option: card.cooldown_none_option || DEFAULT_CARD_CONTRACT.cooldown_none_option,
            cooldown_1h_option: card.cooldown_1h_option || DEFAULT_CARD_CONTRACT.cooldown_1h_option,
            cooldown_4h_option: card.cooldown_4h_option || DEFAULT_CARD_CONTRACT.cooldown_4h_option,
            cooldown_1d_option: card.cooldown_1d_option || DEFAULT_CARD_CONTRACT.cooldown_1d_option,
            cooldown_1w_option: card.cooldown_1w_option || DEFAULT_CARD_CONTRACT.cooldown_1w_option,
            horizon_label: card.horizon_label || DEFAULT_CARD_CONTRACT.horizon_label,
            horizon_notice: card.horizon_notice || DEFAULT_CARD_CONTRACT.horizon_notice,
            sell_budget_label: card.sell_budget_label || DEFAULT_CARD_CONTRACT.sell_budget_label,
            sell_budget_placeholder: card.sell_budget_placeholder || DEFAULT_CARD_CONTRACT.sell_budget_placeholder,
            sell_arm_description: card.sell_arm_description || DEFAULT_CARD_CONTRACT.sell_arm_description,
            sell_presets: Array.isArray(card.sell_presets) && card.sell_presets.length > 0 ? card.sell_presets : DEFAULT_CARD_CONTRACT.sell_presets,
        };
    } catch {
        return DEFAULT_CARD_CONTRACT;
    }
}
