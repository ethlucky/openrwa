package blockchain

import (
	"context"
	"log"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EventListener struct {
	Client *ethclient.Client
}

func NewEventListener(client *ethclient.Client) *EventListener {
	return &EventListener{Client: client}
}

func (l *EventListener) Start(contractAddress common.Address) {
	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
	}

	logs := make(chan types.Log)
	sub, err := l.Client.SubscribeFilterLogs(context.Background(), query, logs)
	if err != nil {
		log.Printf("Failed to subscribe to logs: %v", err)
		return
	}

	go func() {
		for {
			select {
			case err := <-sub.Err():
				log.Printf("Subscription error: %v", err)
				// Reconnect logic would go here
				time.Sleep(5 * time.Second)
			case vLog := <-logs:
				log.Printf("New Log: %v", vLog.TxHash.Hex())
				// Parse log and update DB
			}
		}
	}()
}
