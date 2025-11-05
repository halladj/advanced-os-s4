package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Block struct {
	Index     int
	Timestamp string
	Data      string
	Hash      string
	PrevHash  string
}

// TODO: add lock
type Blockchain struct {
	blocks []Block
}

// NewBlockchain initializes a blockchain with a genesis block
func NewBlockchain() *Blockchain {
	//TODO: create a blackchain with an initial block that
	//      has the Data field set to "GenesisBlock"
	return &Blockchain{}
}

func calculateHash(block Block) string {
	record := fmt.Sprintf("%d%s%s%s", block.Index, block.Timestamp, block.Data, block.PrevHash)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// AddBlock adds a new block to the chain (to be implemented)
func (bc *Blockchain) AddBlock(data string) {
	// TODO: Implement the function.
	// Should lock, create new block, calculate hash, and append
}

// IsValid checks the integrity of the blockchain (to be implemented)
func (bc *Blockchain) IsValid() bool {
	// TODO: implement the function.
	// Should verify each block hash and previous hash consistency
	return false
}
