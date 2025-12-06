package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
)

func main() {

	client, err := ethclient.Dial("wss://ethereum-sepolia-rpc.publicnode.com")
	if err != nil {
		panic(err)
	}
	headers := make(chan *types.Header)
	sub, err := client.SubscribeNewHead(context.Background(), headers)
	if err != nil {
		panic(err)
	}
	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case header := <-headers:
			log.Println("New block found: ", header.Number)
			log.Println("Block mined by: ", header.Coinbase)
			log.Println("Block difficulty: ", header.Difficulty)
			log.Println("Block gas limit: ", header.GasLimit)
			log.Println("header.hash:", header.Hash().Hex())

			block, err := client.BlockByHash(context.Background(), header.Hash())
			if err != nil {
				panic(err)
			}
			fmt.Println(block.Hash().Hex())      // 0xbc10defa8dda384c96a17640d84de5578804945d347072e091b4e5f390ddea7f
			fmt.Println(block.Number().Uint64()) // 3477413
			fmt.Println(block.Time())            // 1529525947
			fmt.Println(block.Nonce())           // 130524141876765836
			fmt.Println(len(block.Transactions()))
		}
	}
}
