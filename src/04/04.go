package main

import (
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"golang.org/x/crypto/sha3"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
)

// 用于生成以太坊风格的密钥对和地址
// 该函数不接受参数，也不返回值
// 主要功能包括：
// 1. 生成ECDSA私钥
// 2. 从私钥推导出公钥
// 3. 计算对应的以太坊地址
func main() {

	privateKey, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}
	privateKeyBytes := crypto.FromECDSA(privateKey)
	// 去掉'0x'
	fmt.Println("Private key:", hexutil.Encode(privateKeyBytes)[2:])
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	// 去掉'0x04'
	fmt.Println("Public key:", hexutil.Encode(publicKeyBytes)[4:])
	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	fmt.Println("Address:", address)

	// 使用Keccak256哈希算法计算公钥哈希
	hash := sha3.NewLegacyKeccak256()
	hash.Write(publicKeyBytes[1:])
	fmt.Println("full:", hexutil.Encode(hash.Sum(nil)[:]))
	// 原长32位，截去12位，保留后20位
	fmt.Println(hexutil.Encode(hash.Sum(nil)[12:]))
}
