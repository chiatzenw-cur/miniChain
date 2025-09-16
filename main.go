package main

import (
	"fmt"
	"math/big"
	"miniChain/blocks"
)

func main() {
	// Create a new blockchain
	bc := blocks.NewBlockchain()

	// Add a block with a transaction
	tx1 := blocks.Tx{
		Version: 1,
		Inputs: []blocks.TxInput{
			{
				PrevOutpoint: blocks.PrevOutpoint{
					Hash:  [32]byte{},
					Index: 0,
				},
				Signature: []byte("Alice sends 50 BTC to Bob"),
			},
		},
		Outputs: []blocks.TxOutput{
			{
				Value:        50,
				ScriptPubKey: []byte("OP_DUP OP_HASH160 1234 OP_EQUALVERIFY OP_CHECKSIG"),
			},
		},
		LockTime: 0,
	}

	block1 := &blocks.Block{
		Header: blocks.BlockHeader{
			Version: 1,
			Bits:    0x207fffff, // Standard difficulty target
		},
		Txs: []blocks.Tx{tx1},
	}

	bc.AddBlock(block1)

	// Print the blockchain
	bc.Print()

	// Verify the blockchain is valid
	fmt.Println("Blockchain validity:", IsChainValid(bc))
}

// IsChainValid checks if the blockchain is valid
func IsChainValid(bc *blocks.Blockchain) bool {
	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]

		// Check if the previous hash matches
		if currentBlock.Header.PrevHash != previousBlock.Hash() {
			return false
		}

		// Check if the block hash is valid
		hash := currentBlock.Hash()
		target := blocks.CalculateTarget(24)
		hashInt := new(big.Int).SetBytes(hash[:])

		if hashInt.Cmp(target) >= 0 {
			return false
		}
	}

	return true
}
