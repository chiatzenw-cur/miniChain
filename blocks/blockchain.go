package blocks

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"time"
)

// Blockchain represents a chain of blocks
type Blockchain struct {
	Blocks []*Block
}

// NewBlockchain creates a new blockchain with the genesis block
func NewBlockchain() *Blockchain {
	genesis := GenesisBlock()
	bc := &Blockchain{
		Blocks: []*Block{genesis},
	}
	return bc
}

// AddBlock adds a new block to the blockchain
func (bc *Blockchain) AddBlock(block *Block) {
	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	block.Header.PrevHash = prevBlock.Hash()
	block.Header.Version = 1
	block.Header.Time = time.Now().UnixNano()

	// Compute merkle root
	merkleRoot, err := block.ComputeMerkleRoot()
	if err != nil {
		panic(err)
	}
	block.Header.MerkleRoot = merkleRoot

	// Implement proof-of-work
	block.Header.Nonce, block.Header.Hash = ProofOfWork(block.Header)

	// Add the block to the chain
	bc.Blocks = append(bc.Blocks, block)
}

// ProofOfWork performs the proof-of-work calculation for a block header
// Returns the nonce and the final hash that satisfies the difficulty
func ProofOfWork(header BlockHeader) (uint32, [32]byte) {
	var hash [32]byte
	var hashInt big.Int
	nonce := uint32(0)
	targetBits := uint(24) // Difficulty level
	target := CalculateTarget(targetBits)

	// Create a buffer to serialize the header
	var buf bytes.Buffer

	for nonce < ^uint32(0) {
		// Update the header with the current nonce
		header.Nonce = nonce

		// Serialize the header to bytes
		buf.Reset()
		binary.Write(&buf, binary.LittleEndian, header.Version)
		buf.Write(header.PrevHash[:])
		buf.Write(header.MerkleRoot[:])
		binary.Write(&buf, binary.LittleEndian, header.Time)
		binary.Write(&buf, binary.LittleEndian, header.Bits)
		binary.Write(&buf, binary.LittleEndian, header.Nonce)

		// Calculate the hash
		hash = sha256.Sum256(buf.Bytes())
		hashInt.SetBytes(hash[:])

		// Check if the hash meets the difficulty requirement
		if hashInt.Cmp(target) == -1 {
			break
		}
		nonce++
	}

	return nonce, hash
}

// CalculateTarget calculates the target threshold for a given difficulty
func CalculateTarget(targetBits uint) *big.Int {
	target := big.NewInt(1)
	target.Lsh(target, uint(256-targetBits))
	return target
}

// GenesisBlock creates the genesis block for the blockchain
func GenesisBlock() *Block {
	block := &Block{
		Header: BlockHeader{
			Version: 1,
			Time:    time.Now().UnixNano(),
		},
		Txs: []Tx{},
	}

	// Compute merkle root for genesis block
	merkleRoot, _ := block.ComputeMerkleRoot()
	block.Header.MerkleRoot = merkleRoot

	// Set nonce to 0 for genesis block
	block.Header.Nonce = 0

	return block
}

// Print prints the blockchain in a human-readable format
func (bc *Blockchain) Print() {
	for i, block := range bc.Blocks {
		fmt.Printf("Block %d:\n", i)
		fmt.Printf("  Version: %d\n", block.Header.Version)
		fmt.Printf("  Previous Hash: %x\n", block.Header.PrevHash)
		fmt.Printf("  Merkle Root: %x\n", block.Header.MerkleRoot)
		fmt.Printf("  Timestamp: %v\n", time.Unix(0, block.Header.Time).UTC())
		fmt.Printf("  Bits: %d\n", block.Header.Bits)
		fmt.Printf("  Nonce: %d\n", block.Header.Nonce)
		fmt.Printf("  Hash: %x\n", block.Hash())
		fmt.Printf("  Transactions: %d\n", len(block.Txs))
		fmt.Println()
	}
}
