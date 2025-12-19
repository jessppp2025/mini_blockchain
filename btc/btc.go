package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Block 区块结构
type Block struct {
	Index      int
	Timestamp  string
	Data       string
	PrevHash   string
	Hash       string
	Nonce      int
	Difficulty int
}

// Blockchain 区块链
type Blockchain struct {
	Chain []Block
}

// NewBlock 创建新区块
func NewBlock(index int, data string, prevHash string, difficulty int) *Block {
	block := &Block{
		Index:      index,
		Timestamp:  time.Now().String(),
		Data:       data,
		PrevHash:   prevHash,
		Nonce:      0,
		Difficulty: difficulty,
	}
	block.Hash = block.mineBlock()
	return block
}

// calculateHash 计算区块哈希
func (b *Block) calculateHash() string {
	record := strconv.Itoa(b.Index) + b.Timestamp + b.Data + b.PrevHash +
		strconv.Itoa(b.Nonce) + strconv.Itoa(b.Difficulty)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// mineBlock PoW挖矿
func (b *Block) mineBlock() string {
	target := strings.Repeat("0", b.Difficulty)

	for {
		hash := b.calculateHash()
		if strings.HasPrefix(hash, target) {
			fmt.Printf("区块%d挖矿成功! Nonce: %d, Hash: %s\n",
				b.Index, b.Nonce, hash)
			return hash
		}
		b.Nonce++
	}
}

// NewGenesisBlock 创建创世区块
func NewGenesisBlock(difficulty int) *Block {
	return NewBlock(0, "Genesis Block", "", difficulty)
}

// AddBlock 添加区块到链
func (bc *Blockchain) AddBlock(data string, difficulty int) {
	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := NewBlock(prevBlock.Index+1, data, prevBlock.Hash, difficulty)
	bc.Chain = append(bc.Chain, *newBlock)
}

// IsChainValid 验证区块链
func (bc *Blockchain) IsChainValid() bool {
	for i := 1; i < len(bc.Chain); i++ {
		currentBlock := bc.Chain[i]
		prevBlock := bc.Chain[i-1]

		// 验证当前区块哈希是否正确
		if currentBlock.Hash != currentBlock.calculateHash() {
			return false
		}

		// 验证前一个区块哈希链接
		if currentBlock.PrevHash != prevBlock.Hash {
			return false
		}

		// 验证工作量证明
		target := strings.Repeat("0", currentBlock.Difficulty)
		if !strings.HasPrefix(currentBlock.Hash, target) {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println("=== 简化版比特币 (PoW) ===")

	// 创建区块链
	difficulty := 7 // 难度：哈希前4位为0
	blockchain := Blockchain{}

	// 添加创世区块
	genesisBlock := NewGenesisBlock(difficulty)
	blockchain.Chain = append(blockchain.Chain, *genesisBlock)

	// 添加新区块
	fmt.Println("\n开始挖矿...")
	blockchain.AddBlock("Alice给Bob转账10 BTC", difficulty)
	blockchain.AddBlock("Bob给Charlie转账5 BTC", difficulty)

	// 验证区块链
	fmt.Println("\n验证区块链:", blockchain.IsChainValid())

	// 打印区块链
	fmt.Println("\n区块链内容:")
	for _, block := range blockchain.Chain {
		fmt.Printf("区块%d: %s (Nonce: %d)\n",
			block.Index, block.Hash[:16]+"...", block.Nonce)
		fmt.Println(block)
	}
}
