package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
	"strings"
)

var StoreABI = `[{"inputs":[{"internalType":"string","name":"_version","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":true,"internalType":"bytes32","name":"key","type":"bytes32"},{"indexed":false,"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"ItemSet","type":"event"},{"inputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"name":"items","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"},{"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"setItem","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"version","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"}]`

/**
 * @description: 查询事件
 */
func main() {

	client, err := ethclient.Dial("https://sepolia-eth.w3node.com/1493c3ea203cb4225c63da251331878bb340be051305b4ce0b8d375d46fbb342/api")
	if err != nil {
		log.Fatal(err)
	}

	if err != nil {
		panic(err)
	}
	contractAddress := common.HexToAddress("0x2958d15bc5b64b11Ec65e623Ac50C198519f8742")
	query := ethereum.FilterQuery{
		// from block to block 限制在10000个区块内
		FromBlock: big.NewInt(6920583),
		ToBlock:   big.NewInt(6930583),
		Addresses: []common.Address{
			contractAddress,
		},
	}
	logs, err := client.FilterLogs(context.Background(), query)
	if err != nil {
		log.Fatal(err)
	}
	contractAbi, err := abi.JSON(strings.NewReader(StoreABI))
	if err != nil {
		log.Fatal(err)
	}
	for _, vLog := range logs {
		fmt.Println("blockHash:", vLog.BlockHash.Hex())
		fmt.Println("blockNumber:", vLog.BlockNumber)
		fmt.Println("transactionHash:", vLog.TxHash.Hex())
		fmt.Println("transactionIndex:", vLog.TxIndex)
		event := struct {
			Key   [32]byte
			Value [32]byte
		}{}

		err := contractAbi.UnpackIntoInterface(&event, "ItemSet", vLog.Data)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("key: %x, value: %x\n", event.Key, event.Value)
		fmt.Println(common.Bytes2Hex(event.Key[:]))
		fmt.Println(common.Bytes2Hex(event.Value[:]))

		var topics []string
		for i := range vLog.Topics {
			topics = append(topics, vLog.Topics[i].Hex())
		}
		fmt.Println("topics[0]=", topics[0])
		if len(topics) > 1 {
			fmt.Println("indexed topics:", topics[1:])
		}
		fmt.Println("topics[1]=", topics[1])

		eventSignature := []byte("ItemSet(bytes32,bytes32)")
		hash := crypto.Keccak256Hash(eventSignature)
		fmt.Println("eventSignature=", hash.Hex())
	}

}
