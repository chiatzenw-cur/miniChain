package blocks

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
)

type PrevOutpoint struct {
	Hash  [32]byte
	Index uint32
}
type TxInput struct {
	PrevOutpoint PrevOutpoint
	Signature    []byte
}

type TxOutput struct {
	Value        int64
	ScriptPubKey []byte
}

type Tx struct {
	Version  int32
	Inputs   []TxInput
	Outputs  []TxOutput
	LockTime uint32
}

func (tx *Tx) Hash() [32]byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, tx.Version)
	binary.Write(&buf, binary.LittleEndian, uint32(len(tx.Inputs)))
	for _, in := range tx.Inputs {
		buf.Write(in.PrevOutpoint.Hash[:])
		binary.Write(&buf, binary.LittleEndian, in.PrevOutpoint.Index)
		binary.Write(&buf, binary.LittleEndian, uint32(len(in.Signature)))
		buf.Write(in.Signature)
	}
	binary.Write(&buf, binary.LittleEndian, uint32(len(tx.Outputs)))
	for _, out := range tx.Outputs {
		binary.Write(&buf, binary.LittleEndian, out.Value)
		binary.Write(&buf, binary.LittleEndian, uint32(len(out.ScriptPubKey)))
		buf.Write(out.ScriptPubKey)
	}
	binary.Write(&buf, binary.LittleEndian, tx.LockTime)

	hash1 := sha256.Sum256(buf.Bytes())
	hash2 := sha256.Sum256(hash1[:])
	return hash2
}
