package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
)

// main 函数是程序的入口点。该函数连接到以太坊 Sepolia 测试网络，
// 获取链ID和最新区块号，并查询指定区块中的所有交易信息，
// 包括交易哈希、发送方地址、接收方地址、金额、Gas等数据以及交易回执状态。
//
// 参数：
//
//	无
//
// 返回值：
//
//	无
func main() {
	//client, err := ethclient.Dial("https://cloudflare-eth.com")

	//client, err := ethclient.Dial("https://sepolia-eth.w3node.com/1493c3ea203cb4225c63da251331878bb340be051305b4ce0b8d375d46fbb342/api")

	//连接到以太坊 Sepolia 公共 RPC 节点
	client, err := ethclient.Dial("https://ethereum-sepolia-rpc.publicnode.com")
	if err != nil {
		log.Fatal(err)
	}

	// 获取当前区块链的链ID（用于后续签名验证）
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	var allBlockNumber uint64

	// 查询最新的区块编号
	allBlockNumber, err = client.BlockNumber(context.Background())
	fmt.Println("allBlockNumber:", allBlockNumber)

	// 指定要查询的区块号并获取对应区块的信息
	blockNumber := big.NewInt(5671744)
	//这段代码的作用是获取并遍历以太坊Sepolia测试网络上第5671744号区块内的所有交易数据。
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	// 遍历指定区块中的所有交易，并输出每笔交易的基本信息与执行状态
	for _, tx := range block.Transactions() {
		fmt.Println("tx-Hash:", tx.Hash().Hex())
		fmt.Println("tx-Value:", tx.Value())
		fmt.Println("tx-Gas:", tx.Gas())
		fmt.Println("tx-GasPrice:", tx.GasPrice().Uint64())
		fmt.Println("tx-Nonce:", tx.Nonce())
		fmt.Println("tx-To:", tx.To().Hex())
		fmt.Println("tx-Data:", tx.Data())

		// 使用 EIP155 签名规则恢复交易发送者的地址
		if sender, err := types.Sender(types.NewEIP155Signer(chainID), tx); err == nil {
			fmt.Println("sender", sender.Hex()) // 0x2CdA41645F2dBffB852a605E92B185501801FC28
		} else {
			log.Fatal(err)
		}

		// 获取该交易在区块链上的执行回执
		receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("tx-Status:", receipt.Status)
		fmt.Println("tx-GasUsed:", receipt.GasUsed)
		fmt.Println("tx-logs:", receipt.Logs)
		break
	}

	// 根据区块哈希查询其中包含的交易数量
	blockHash := common.HexToHash("0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5")
	count, err := client.TransactionCount(context.Background(), blockHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("count:", count)
	// 遍历该区块中的每一笔交易并打印其哈希值
	for idx := uint(0); idx < count; idx++ {
		tx, err := client.TransactionInBlock(context.Background(), blockHash, idx)
		if err != nil {
			log.Fatal(err)
		}
		// tx.Hash() 是该区块中某一笔交易的哈希
		fmt.Println("tx-Hash:", tx.Hash().Hex())
		break
	}
	fmt.Println("blockHash:", blockHash)

	// 根据交易哈希直接查询对应的交易对象及是否处于待处理状态
	txHash := common.HexToHash("0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5")
	tx, isPending, err := client.TransactionByHash(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(isPending)
	fmt.Println(tx.Hash().Hex())
}
