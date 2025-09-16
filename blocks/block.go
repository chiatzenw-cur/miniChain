package blocks

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
)

type BlockHeader struct {
	Version    int32
	PrevHash   [32]byte
	MerkleRoot [32]byte
	Time       int64
	Bits       uint32
	Nonce      uint32
	Hash       [32]byte
}

type Block struct {
	Header BlockHeader
	Txs    []Tx
}

// CalculateBlockHash computes the SHA-256 hash of a block header
func (h *BlockHeader) CalculateBlockHash() [32]byte {
	var buf bytes.Buffer

	// Write version
	binary.Write(&buf, binary.LittleEndian, h.Version)

	// Write previous hash
	buf.Write(h.PrevHash[:])

	// Write merkle root
	buf.Write(h.MerkleRoot[:])

	// Write timestamp
	binary.Write(&buf, binary.LittleEndian, h.Time)

	// Write bits
	binary.Write(&buf, binary.LittleEndian, h.Bits)

	// Write nonce
	binary.Write(&buf, binary.LittleEndian, h.Nonce)

	hash1 := sha256.Sum256(buf.Bytes())
	hash2 := sha256.Sum256(hash1[:])
	return hash2
}

// Hash returns the block's hash
func (b *Block) Hash() [32]byte {
	return b.Header.CalculateBlockHash()
}

// SetHash sets the block's hash
func (h *BlockHeader) SetHash(hash [32]byte) {
	h.Hash = hash
}

// ComputeMerkleRoot computes the merkle root of the block's transactions
func (b *Block) ComputeMerkleRoot() ([32]byte, error) {
	if len(b.Txs) == 0 {
		return [32]byte{}, nil
	}

	// Start with transaction hashes
	hashes := make([][32]byte, len(b.Txs))
	for i, tx := range b.Txs {
		hashes[i] = tx.Hash()
	}

	// Build the merkle tree
	for len(hashes) > 1 {
		nextLevel := make([][32]byte, (len(hashes)+1)/2)
		for i := range nextLevel {
			left := hashes[i*2]

			// If odd number of nodes, duplicate the last node
			right := left
			if i*2+1 < len(hashes) {
				right = hashes[i*2+1]
			}

			// Concatenate and hash
			var buf bytes.Buffer
			buf.Write(left[:])
			buf.Write(right[:])
			hash := sha256.Sum256(buf.Bytes())
			nextLevel[i] = hash
		}
		hashes = nextLevel
	}

	return hashes[0], nil
}
