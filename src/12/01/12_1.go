package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"learn_geth/src/10/abigen/store"
	"log"
	"math/big"
)

const contactAddress = "0x8D4141ec2b522dE5Cf42705C3010541B4B3EC24e"

func main() {

	client, err := ethclient.Dial("wss://ethereum-sepolia-rpc.publicnode.com")

	if err != nil {
		panic(err)
	}
	storeContract, err := store.NewStore(common.HexToAddress(contactAddress), client)
	if err != nil {
		log.Fatal(err)
	}
	privateKey, err := crypto.HexToECDSA("8bc8c9bd37ff65dbca5e14583ee17c00450112cf000926fb1fbc156afdd2ab53")
	if err != nil {
		log.Fatal(err)
	}

	var key [32]byte
	var value [32]byte
	copy(key[:], []byte("demo_save_key"))
	copy(value[:], []byte("demo_save_value11111"))

	opts, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(11155111))
	if err != nil {
		log.Fatal(err)
	}
	tx, err := storeContract.SetItem(opts, key, value)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tx.Hash())
	callOpt := &bind.CallOpts{Context: context.Background()}
	valueContract, err := storeContract.Items(callOpt, key)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("is value saving in contract equals to origin value:", valueContract == value)
}
