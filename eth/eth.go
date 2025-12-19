package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// Validator 验证者
type Validator struct {
	Address    string
	Stake      int // 质押的代币数量
	StakeAge   int // 币龄（简化版，实际更复杂）
	IsSelected bool
}

// Block 区块结构
type Block struct {
	Index      int
	Timestamp  string
	Data       string
	PrevHash   string
	Hash       string
	Validator  string
	TotalStake int
}

// PoSBlockchain 权益证明区块链
type PoSBlockchain struct {
	Chain      []Block
	Validators []Validator
}

// NewPoSBlock 创建新区块
func NewPoSBlock(index int, data string, prevHash string, validator string, totalStake int) *Block {
	block := &Block{
		Index:      index,
		Timestamp:  time.Now().String(),
		Data:       data,
		PrevHash:   prevHash,
		Validator:  validator,
		TotalStake: totalStake,
	}
	block.Hash = block.calculateHash()
	return block
}

func (b *Block) calculateHash() string {
	record := strconv.Itoa(b.Index) + b.Timestamp + b.Data + b.PrevHash + b.Validator
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// selectValidator 选择验证者（简化版）
func (bc *PoSBlockchain) selectValidator() string {
	rand.Seed(time.Now().UnixNano())

	// 计算总权益
	totalStake := 0
	for _, v := range bc.Validators {
		totalStake += v.Stake
	}

	// 根据权益权重选择（简化版，实际使用更复杂的随机算法）
	if totalStake == 0 {
		return ""
	}

	// 模拟权益证明的选择过程
	selection := rand.Intn(totalStake)
	cumulative := 0

	for i, v := range bc.Validators {
		cumulative += v.Stake
		if selection < cumulative {
			bc.Validators[i].IsSelected = true
			return v.Address
		}
	}
	return ""
}

// AddValidator 添加验证者
func (bc *PoSBlockchain) AddValidator(address string, stake int) {
	validator := Validator{
		Address:    address,
		Stake:      stake,
		StakeAge:   0,
		IsSelected: false,
	}
	bc.Validators = append(bc.Validators, validator)
}

// AddBlock 添加区块
func (bc *PoSBlockchain) AddBlock(data string) {
	// 选择验证者
	validator := bc.selectValidator()
	if validator == "" {
		fmt.Println("没有验证者可用")
		return
	}

	// 计算总权益
	totalStake := 0
	for _, v := range bc.Validators {
		totalStake += v.Stake
	}

	// 创建新区块
	var prevHash string
	if len(bc.Chain) > 0 {
		prevHash = bc.Chain[len(bc.Chain)-1].Hash
	}

	newBlock := NewPoSBlock(len(bc.Chain), data, prevHash, validator, totalStake)
	bc.Chain = append(bc.Chain, *newBlock)

	fmt.Printf("区块%d由验证者 %s 创建 (权益: ", newBlock.Index, validator)
	for _, v := range bc.Validators {
		if v.Address == validator {
			fmt.Printf("%d)\n", v.Stake)
			break
		}
	}
}

// SlashValidator 惩罚作恶验证者
func (bc *PoSBlockchain) SlashValidator(address string, penalty int) {
	for i := range bc.Validators {
		if bc.Validators[i].Address == address {
			if bc.Validators[i].Stake > penalty {
				bc.Validators[i].Stake -= penalty
				fmt.Printf("验证者 %s 被罚没 %d 代币，剩余 %d\n",
					address, penalty, bc.Validators[i].Stake)
			} else {
				bc.Validators[i].Stake = 0
				fmt.Printf("验证者 %s 被移除\n", address)
			}
			break
		}
	}
}

func main() {
	fmt.Println("=== 简化版以太坊 (PoS) ===")

	// 创建PoS区块链
	blockchain := PoSBlockchain{}

	// 添加验证者
	blockchain.AddValidator("Validator_A", 1000)
	blockchain.AddValidator("Validator_B", 1500)
	blockchain.AddValidator("Validator_C", 800)
	blockchain.AddValidator("Validator_D", 2000)

	// 显示验证者信息
	fmt.Println("\n验证者列表:")
	for _, v := range blockchain.Validators {
		fmt.Printf("  %s: 质押 %d 代币\n", v.Address, v.Stake)
	}

	// 创建创世区块
	genesisBlock := NewPoSBlock(0, "Genesis Block", "", "System", 0)
	blockchain.Chain = append(blockchain.Chain, *genesisBlock)

	// 添加新区块
	fmt.Println("\n创建区块过程:")
	blockchain.AddBlock("智能合约执行: 交易1")
	blockchain.AddBlock("智能合约执行: 交易2")
	blockchain.AddBlock("智能合约执行: 交易3")

	// 模拟惩罚机制
	fmt.Println("\n模拟惩罚机制:")
	blockchain.SlashValidator("Validator_B", 500)

	// 继续添加区块
	blockchain.AddBlock("智能合约执行: 交易4")

	// 显示区块链
	fmt.Println("\n区块链内容:")
	for _, block := range blockchain.Chain {
		fmt.Printf("区块%d: %s (验证者: %s)\n",
			block.Index, block.Hash[:16]+"...", block.Validator)
		fmt.Println(block)
	}
}
