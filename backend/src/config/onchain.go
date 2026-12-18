package config

import (
    "fmt"
    "os"
    "strings"
)

type OnchainConfig struct {
    RPCURL string
    AgentWalletPrivateKey string
    AgentTaskManager string
    PulsarProtocol string
    IDRXAddress string
    Timelock string
}

func LoadOnchain() (OnchainConfig, error) {
    onchainConfig := OnchainConfig{
        RPCURL: strings.TrimSpace(os.Getenv("ALCHEMY_RPC_URL")),
        AgentWalletPrivateKey: strings.TrimPrefix(strings.TrimSpace(os.Getenv("AGENT_WALLET_PRIVATE_KEY")), "0x"),
        AgentTaskManager: strings.TrimSpace(os.Getenv("AGENT_TASK_MANAGER_ADDRESS")),
        PulsarProtocol: strings.TrimSpace(os.Getenv("PULSAR_PROTOCOL")),
        IDRXAddress: strings.TrimSpace(os.Getenv("IDRX_ADDRESS")),
        Timelock: strings.TrimSpace(os.Getenv("TIMELOCK_ADDRESS")),
    }

    switch {
    case onchainConfig.RPCURL == "":
        return OnchainConfig{}, fmt.Errorf("onchain: ALCHEMY_RPC_URL not set")
    case onchainConfig.AgentWalletPrivateKey == "":
        return OnchainConfig{}, fmt.Errorf("onchain: AGENT_WALLET_PRIVATE_KEY not set")
    case onchainConfig.AgentTaskManager == "":
        return OnchainConfig{}, fmt.Errorf("onchain: AGENT_TASK_MANAGER_ADDRESS not set")
    }

    return onchainConfig, nil
}
