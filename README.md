<div align="center">

# <img src="./frontend/public/logo.png" width="320" alt="PulsarFi" />

### Asset-backed Indonesian equity tokenization on Arbitrum Sepolia

[![Solidity](https://img.shields.io/badge/Solidity-^0.8.20-363636?logo=solidity)](https://soliditylang.org/)
[![Foundry](https://img.shields.io/badge/Foundry-Framework-yellow)](https://book.getfoundry.sh/)
[![Go](https://img.shields.io/badge/Go-Gin-00ADD8?logo=go)](https://go.dev/)
[![Next.js](https://img.shields.io/badge/Next.js-16-black?logo=nextdotjs)](https://nextjs.org/)
[![Arbitrum](https://img.shields.io/badge/Arbitrum-Sepolia-28A0F0)](https://arbitrum.io/)

**PulsarFi turns selected IDX equities into 1:1 PulsarStock receipts with custodian attestations, IDRX settlement, Uniswap V4 liquidity, and an on-chain agent that trades under user-set guardrails.**

[Explore Docs](https://pulsarfi-docs.vercel.app) · [Frontend](./frontend) · [Backend](./backend) · [Smart Contracts](./smart-contract) · [Mobile App](https://github.com/hafidluqman50/pulsarfi-app)

Demo custodian wallets and the operator flow for judging are documented in [Judge Demo Access](https://pulsarfi-docs.vercel.app/docs/judge-demo-access). Custodian private keys are not published publicly; the trading flow remains self-serve with any Arbitrum Sepolia wallet.

<br/>

<img src="https://img.shields.io/badge/RWA-IDX%20Equities-c8102e?style=for-the-badge" alt="RWA IDX Equities"/>
<img src="https://img.shields.io/badge/Settlement-IDRX-16110e?style=for-the-badge" alt="IDRX Settlement"/>
<img src="https://img.shields.io/badge/Custody-3%2F5%20Multisig-1f7a4b?style=for-the-badge" alt="Custody Multisig"/>
<img src="https://img.shields.io/badge/Liquidity-Uniswap%20V4-ff007a?style=for-the-badge" alt="Uniswap V4"/>

</div>

---

## Overview

**A Note on Development:** This project was built with strict architectural oversight. While AI tools were leveraged to accelerate development, every line of code was explicitly directed, reviewed, and deeply understood. There is no 'vibecoding' here. AI acts solely as a velocity multiplier for a deliberately engineered system.

PulsarFi tokenizes Indonesian public equities into `PulsarStock` tokens on Arbitrum Sepolia. Each token is an ERC-20 per IDX equity (`BUMIP`, `ENRGP`, `BRPTP`, …), backed 1:1 by shares held in custody at KSEI and paired against IDRX liquidity in a Uniswap V4 pool. Price discovery comes from the AMM, not an external oracle.

The product surface:

- **Markets** — browse tokenized equities, IDX prices, IHSG, and token detail pages.
- **Portfolio** — wallet holdings, transfers, swaps, and redemption requests.
- **Quasar** — the in-app agent: ask for analysis, charts, news, or a trade, and it either answers or prepares an on-chain task you arm yourself.
- **Custodian console** — mint proposals, reserve attestations, approvals, and redemption access.
- **Protocol** — mint, swap, and redeem through the contracts.

Holding and swapping are permissionless. KYC is enforced only at the redemption gateway, when a token is converted back to a physical security.

## Architecture

```mermaid
flowchart TB
  User[User Wallet] --> Frontend[Next.js Frontend]
  Custodian[Custodian Wallet] --> Frontend

  Frontend --> API[Go API<br/>Gin + GORM]
  API --> DB[(PostgreSQL)]
  API --> Yahoo[Yahoo Finance<br/>IDX + IHSG Prices]
  API --> Chain[Arbitrum Sepolia RPC]

  API --> Agent[Quasar / Nova / Comet<br/>CloudWeGo Eino]

  Frontend --> Wallet[RainbowKit + Wagmi]
  Wallet --> Protocol[PulsarProtocol<br/>UUPS + 3/5 Multisig]
  Protocol --> PStock[PulsarStock ERC20]
  Protocol --> PM[Uniswap V4 PoolManager]
  PM --> Hook[PulsarSwapHook<br/>swapFeeBps]
  Protocol --> IDRX[IDRX<br/>src/mocks]

  Agent --> ATM[AgentTaskManager<br/>budget + cooldown guardrails]
  ATM --> Protocol

  Custodian --> Protocol
```

## Flow

```mermaid
sequenceDiagram
  participant C as Custodian
  participant U as User
  participant P as PulsarProtocol
  participant V4 as Uniswap V4 Pool
  participant A as AgentTaskManager

  C->>P: requestMint(ticker, amounts, attestation)
  C->>P: approveMint x3/5
  C->>P: executeMint(proposalId, sqrtPriceX96)
  P->>P: deploy PulsarStock lazily
  P->>V4: seed token/IDRX pool
  U->>V4: swapV4(ticker, amountIn, minOut, buyStock)
  U->>A: arm task (budget, cap, cooldown)
  A->>P: executeTrade -> swapV4
  U->>P: requestRedeem(ticker, amount)
  C->>P: approveRedeem x3/5
  P->>P: executeRedeem (KYC gate)
```

## Agent system

Quasar (supervisor) talks to the user and routes work to Nova (analysis, charts, news) and Comet (execution). It runs on CloudWeGo Eino inside the Go backend; the model provider is selected by environment.

Trades are self-custodial: the user arms a `Task` on `AgentTaskManager` first. The contract enforces the guardrails on-chain — total budget, per-trade cap, and cooldown — and the agent can only ever submit within them. Nothing is delegated custody.

## Deployed contracts (Arbitrum Sepolia)

Deployed on 2026-12-18 from block `338632448`. Full list and notes: [Contracts & Faucet](https://pulsarfi-docs.vercel.app/docs/contracts-faucet).

| Contract | Address |
|---|---|
| PulsarProtocol proxy | `0xf5633871aB5b3e10F28D485c0a859824e2A52E34` |
| PulsarProtocol implementation | `0xB259e1e0d416d2A9869eeFfCF1160208e3A1148A` |
| PulsarProtocolOps | `0x24A689bf6316316D4F579244ec125922Ac7fdf52` |
| PulsarSwapHook | `0xE9E9d44ec8de186A15867827219E0959554e68Ec` |
| AgentTaskManager | `0x5Ad9BbeB4Bb4eeE611875F68467cF19189F70558` |
| TimelockController (24 h) | `0xb77dE6633C51CeC1B70349BE1D0cF218b32D4432` |
| Admin Safe (2-of-3) | `0x8Ce857C4F0a645A14075Fc9983d5E66773a3Ed6F` |
| Treasury Safe (2-of-3) | `0xaFA1642844103C79864C50823C691d998b7218AF` |
| Uniswap V4 PoolManager (Uniswap) | `0xFB3e0C6F74eB1a21CC1Da29aeC80D2Dfe6C9a317` |
| IDRX mock | `0x03b53A71C5517907006EAb512A31C1eD5a56Ae64` |

| Token | Address |
|---|---|
| BUMIP | `0x47c3c8985B4C8212591f3ba1997650cfe111ADf3` |
| ENRGP | `0x65977F7De6b97dA14946deDF735e851BcE0Dfb48` |
| BBRIP | `0x0012Ba0e461C52b8505BF76A2f4ca7C51BfeDCA6` |
| BRPTP | `0x098969aE72F8F3c0D7A488de88151D74Be372Ba3` |
| PTROP | `0x8D218bd670743C204B740ebbd4217552427B942b` |
| BMRIP | `0xc9F4aB5f80159D57c1Ad34642d8D91FE1B7649FE` |
| BBCAP | `0x95D4D8cb464685414D38eBedFc37213905Fc05D6` |
| BDMNP | `0x55cde094AF34cc1d0505993E0A4283dd789BDDC7` |

## Stack

| Layer | Technology |
|---|---|
| Frontend | Next.js 16, React, TailwindCSS, RainbowKit, Wagmi, React Query |
| Backend | Go, Gin, GORM, PostgreSQL, CloudWeGo Eino |
| Smart contracts | Solidity, Foundry, UUPS, OpenZeppelin, Uniswap V4 (PoolManager + hook) |
| Data | Yahoo Finance chart API, on-chain V4 pool, custodian attestations |
| Network | Arbitrum Sepolia |

## Repository

```text
frontend/        Next.js app for markets, portfolio, swap, Quasar, and custodian console
backend/         Go API for auth, market data, custodian workflows, and the agent
  src/app/core/agent/       agentcore: domain types and ports
  src/app/helper/           pure agent helpers
  src/config/               env, database, on-chain settings
  src/service/external/     chain, market data, storage, email
  src/service/agent/        orchestrator, chat, task, subtask, checkpoint, and the three roles
smart-contract/  Foundry project for PulsarProtocol, PulsarStock, AgentTaskManager
docs/            Docusaurus documentation source and implementation plans
```

## Quick Start

```bash
cd smart-contract
cp .env.example .env
forge build
forge test
```

```bash
cd backend
cp .env.example .env
go run main.go
```

```bash
cd frontend
npm install
npm run dev
```

## Docs

Full documentation lives at [pulsarfi-docs.vercel.app](https://pulsarfi-docs.vercel.app). Implementation plans and the agent flow map are in [`docs/plans/`](./docs/plans) and [`backend/src/service/agent/README.md`](./backend/src/service/agent/README.md).
