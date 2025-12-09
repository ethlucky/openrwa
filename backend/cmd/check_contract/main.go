package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("http://localhost:8545")
	if err != nil {
		log.Fatalf("Failed to connect to the Ethereum client: %v", err)
	}

	address := common.HexToAddress(os.Getenv("FACTORY_ADDRESS"))
	bytecode, err := client.CodeAt(context.Background(), address, nil)
	if err != nil {
		log.Fatalf("Failed to retrieve contract code: %v", err)
	}

	if len(bytecode) == 0 {
		fmt.Printf("No contract code at address: %s\n", address.Hex())
	} else {
		fmt.Printf("Contract code found at address: %s\n", address.Hex())
	}
}
