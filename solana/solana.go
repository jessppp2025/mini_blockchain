package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// PoHEntry PoH条目
type PoHEntry struct {
	Hash      string
	PrevHash  string
	Timestamp int64
	Data      string
}

// PoHGenerator PoH生成器
type PoHGenerator struct {
	Entries []PoHEntry
}

// Leader 领导者节点
type Leader struct {
	Address string
	Stake   int
}

// SolanaBlock 区块结构
type SolanaBlock struct {
	Slot       int      // 时间槽
	PoHHash    string   // PoH哈希
	PrevHash   string   // 前一个区块哈希
	Txs        []string // 交易列表
	Leader     string   // 领导者地址
	Signatures []string // 验证者签名
}

// SolanaBlockchain Solana区块链
type SolanaBlockchain struct {
	Chain       []SolanaBlock
	PoH         PoHGenerator
	Leaders     []Leader
	CurrentSlot int
}

// generatePoH 生成PoH序列
func (p *PoHGenerator) generatePoH(data string) PoHEntry {
	var prevHash string
	var timestamp int64

	if len(p.Entries) > 0 {
		prevHash = p.Entries[len(p.Entries)-1].Hash
		timestamp = time.Now().UnixNano()
	} else {
		prevHash = "0"
		timestamp = time.Now().UnixNano()
	}

	// 连续哈希计算（简化版VDF）
	hashInput := prevHash + strconv.FormatInt(timestamp, 10) + data
	hash := sha256.Sum256([]byte(hashInput))
	hashStr := hex.EncodeToString(hash[:])

	// 再次哈希以模拟不可并行计算
	finalHash := sha256.Sum256([]byte(hashStr + strconv.FormatInt(timestamp, 10)))
	finalHashStr := hex.EncodeToString(finalHash[:])

	entry := PoHEntry{
		Hash:      finalHashStr,
		PrevHash:  prevHash,
		Timestamp: timestamp,
		Data:      data,
	}

	p.Entries = append(p.Entries, entry)
	return entry
}

// verifyPoH 验证PoH条目
func (p *PoHGenerator) verifyPoH(entry PoHEntry) bool {
	// 快速验证哈希
	hashInput := entry.PrevHash + strconv.FormatInt(entry.Timestamp, 10) + entry.Data
	hash := sha256.Sum256([]byte(hashInput))
	hashStr := hex.EncodeToString(hash[:])

	finalHash := sha256.Sum256([]byte(hashStr + strconv.FormatInt(entry.Timestamp, 10)))
	finalHashStr := hex.EncodeToString(finalHash[:])

	return finalHashStr == entry.Hash
}

// selectLeader 选择领导者（简化版PoS）
func (s *SolanaBlockchain) selectLeader() string {
	totalStake := 0
	for _, leader := range s.Leaders {
		totalStake += leader.Stake
	}

	if totalStake == 0 {
		return ""
	}

	// 简化版选择：轮流选择
	slotIndex := s.CurrentSlot % len(s.Leaders)
	return s.Leaders[slotIndex].Address
}

// CreateBlock 创建区块
func (s *SolanaBlockchain) CreateBlock(txs []string) {
	// 选择领导者
	leader := s.selectLeader()
	if leader == "" {
		fmt.Println("没有可用的领导者")
		return
	}

	// 生成PoH条目
	pohData := fmt.Sprintf("Slot_%d_Transactions_%d", s.CurrentSlot, len(txs))
	pohEntry := s.PoH.generatePoH(pohData)

	// 确定前一个区块哈希
	var prevHash string
	if len(s.Chain) > 0 {
		prevHash = s.Chain[len(s.Chain)-1].PoHHash
	} else {
		prevHash = "0"
	}

	// 创建新区块
	block := SolanaBlock{
		Slot:       s.CurrentSlot,
		PoHHash:    pohEntry.Hash,
		PrevHash:   prevHash,
		Txs:        txs,
		Leader:     leader,
		Signatures: []string{"Validator1_Sig", "Validator2_Sig"}, // 简化版
	}

	s.Chain = append(s.Chain, block)
	s.CurrentSlot++

	fmt.Printf("时隙 %d: 领导者 %s 创建区块，PoH哈希: %s...\n",
		block.Slot, block.Leader, block.PoHHash[:16])
	fmt.Printf("  包含交易: %v\n", block.Txs)
}

// VerifyBlock 验证区块
func (s *SolanaBlockchain) VerifyBlock(block SolanaBlock) bool {
	// 验证PoH
	if len(s.PoH.Entries) <= block.Slot {
		return false
	}

	pohEntry := s.PoH.Entries[block.Slot]
	if !s.PoH.verifyPoH(pohEntry) {
		return false
	}

	// 验证区块哈希链接
	if block.Slot > 0 {
		prevBlock := s.Chain[block.Slot-1]
		if block.PrevHash != prevBlock.PoHHash {
			return false
		}
	}

	// 验证签名数量（简化版）
	if len(block.Signatures) < 1 { // 实际需要2/3多数
		return false
	}

	return true
}

func main() {
	fmt.Println("=== 简化版Solana (PoH + PoS) ===")

	// 创建Solana区块链
	solana := SolanaBlockchain{
		PoH: PoHGenerator{},
		Leaders: []Leader{
			{Address: "Leader_A", Stake: 1000},
			{Address: "Leader_B", Stake: 1500},
			{Address: "Leader_C", Stake: 800},
		},
		CurrentSlot: 0,
	}

	// 显示领导者信息
	fmt.Println("\n领导者列表:")
	for _, leader := range solana.Leaders {
		fmt.Printf("  %s: 质押 %d 代币\n", leader.Address, leader.Stake)
	}

	// 生成PoH序列（模拟预先生成）
	fmt.Println("\n生成PoH历史序列...")
	for i := 0; i < 5; i++ {
		solana.PoH.generatePoH(fmt.Sprintf("初始数据_%d", i))
	}

	// 创建区块
	fmt.Println("\n创建区块过程:")
	solana.CreateBlock([]string{"Tx1: A→B 10 SOL", "Tx2: C→D 5 SOL"})
	solana.CreateBlock([]string{"Tx3: 智能合约调用", "Tx4: NFT交易"})
	solana.CreateBlock([]string{"Tx5: D→E 3 SOL", "Tx6: F→G 7 SOL", "Tx7: H→I 2 SOL"})

	// 验证区块
	fmt.Println("\n验证区块:")
	for i, block := range solana.Chain {
		if solana.VerifyBlock(block) {
			fmt.Printf("  区块%d 验证通过\n", i)
		} else {
			fmt.Printf("  区块%d 验证失败\n", i)
		}
	}

	// 显示PoH历史
	fmt.Println("\nPoH历史序列（最后5个）:")
	start := len(solana.PoH.Entries) - 5
	if start < 0 {
		start = 0
	}
	for i := start; i < len(solana.PoH.Entries); i++ {
		entry := solana.PoH.Entries[i]
		fmt.Printf("  条目%d: %s... (前驱: %s...)\n",
			i, entry.Hash[:16], entry.PrevHash[:8])
	}

	// 性能模拟
	fmt.Println("\n性能统计:")
	fmt.Printf("  总时隙数: %d\n", solana.CurrentSlot)
	fmt.Printf("  总交易数: %d\n", func() int {
		total := 0
		for _, block := range solana.Chain {
			total += len(block.Txs)
		}
		return total
	}())
}
