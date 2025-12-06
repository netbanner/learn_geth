package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"log"
	"math/big"
)

// main 函数是程序的入口点。该函数演示了如何使用 ethclient 连接到 Ethereum Sepolia 测试网络，
// 并通过区块哈希或区块号获取区块中的交易回执信息，同时也展示了如何根据交易哈希查询单个交易的回执。
// 主要流程包括：
// 1. 建立与 Ethereum 节点的连接；
// 2. 使用区块哈希和区块号分别获取对应的交易回执列表并进行比较；
// 3. 打印部分回执字段以供验证；
// 4. 根据指定的交易哈希查询其交易回执，并输出关键信息。
func main() {
	// 初始化一个 Ethereum 客户端，连接到 Sepolia 公共 RPC 节点
	client, err := ethclient.Dial("https://ethereum-sepolia-rpc.publicnode.com")
	if err != nil {
		log.Fatal(err)
	}

	// 指定要查询的区块号和区块哈希（用于后续获取区块内的所有交易回执）
	blockNumber := big.NewInt(5671744)
	blockHash := common.HexToHash("0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5")

	// 通过区块哈希获取该区块的所有交易回执
	receiptByHash, err := client.BlockReceipts(context.Background(), rpc.BlockNumberOrHashWithHash(blockHash, false))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("receiptByHash:", receiptByHash)

	// 通过区块号获取该区块的所有交易回执
	receiptsByNum, err := client.BlockReceipts(context.Background(), rpc.BlockNumberOrHashWithNumber(rpc.BlockNumber(blockNumber.Int64())))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("receiptsByNum:", receiptsByNum)

	// 对比两种方式获取的第一个回执是否一致，并打印相关字段做进一步确认
	fmt.Println(receiptByHash[0] == receiptsByNum[0])
	fmt.Println(receiptByHash[0].TxHash == receiptsByNum[0].TxHash)
	fmt.Println(receiptByHash[0].BlockHash == receiptsByNum[0].BlockHash)

	// 遍历其中一个回执数组，打印每笔回执的关键信息（只处理第一条数据）
	for _, receipt := range receiptsByNum {
		fmt.Println(receipt.TxHash.Hex())
		fmt.Println(receipt.BlockHash.Hex())
		fmt.Println(receipt.Logs)
		fmt.Println(receipt.Status)
		fmt.Println(receipt.TransactionIndex)
		fmt.Println(receipt.GasUsed)
		fmt.Println(receipt.ContractAddress)
		break
	}

	// 指定一笔具体的交易哈希，用于单独查询这笔交易的回执信息
	txHash := common.HexToHash("0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5")

	// 查询指定交易哈希的交易回执
	receipt, err := client.TransactionReceipt(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}

	// 输出该笔交易回执的各项重要属性
	fmt.Println("receipt-Status:", receipt.Status)
	fmt.Println("receipt-TxHash:", receipt.TxHash.Hex())
	fmt.Println("receipt-BlockHash:", receipt.BlockHash.Hex())
	fmt.Println("receipt-TransactionIndex:", receipt.TransactionIndex)
	fmt.Println("receipt-ContractAddress:", receipt.ContractAddress)
}
