package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

// block represents a single block in the blockchain
type block struct {
	Transaction  string
	Nonce        int
	PreviousHash string
	CurrentHash  string
	Index        int
	Timestamp    string
}

// Blockchain holds the chain of blocks
var Blockchain []*block

// CalculateHash computes the SHA-256 hash by concatenating:
// transaction + nonce + previousHash + index + timestamp
func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return fmt.Sprintf("%x", hash)
}

// NewBlock creates a new block and appends it to the blockchain
func NewBlock(transaction string, nonce int, previousHash string) *block {
	index := len(Blockchain)
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	// Concatenate all fields for hashing
	dataToHash := transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp

	newBlock := &block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		CurrentHash:  CalculateHash(dataToHash),
		Index:        index,
		Timestamp:    timestamp,
	}

	Blockchain = append(Blockchain, newBlock)
	return newBlock
}

// ListBlocks prints all blocks in the blockchain in a formatted way
func ListBlocks() {
	fmt.Println("\n" + "═══════════════════════════════════════════════════════════════")
	fmt.Println("                        BLOCKCHAIN LEDGER                       ")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	for _, b := range Blockchain {
		fmt.Printf("\n  Block #%d\n", b.Index)
		fmt.Println("  ─────────────────────────────────────────────────────────────")
		fmt.Printf("  %-15s : %s\n", "Transaction", b.Transaction)
		fmt.Printf("  %-15s : %d\n", "Nonce", b.Nonce)
		fmt.Printf("  %-15s : %s\n", "Timestamp", b.Timestamp)
		fmt.Printf("  %-15s : %s\n", "Previous Hash", b.PreviousHash)
		fmt.Printf("  %-15s : %s\n", "Current Hash", b.CurrentHash)
		fmt.Println("  ─────────────────────────────────────────────────────────────")
	}
	fmt.Println("═══════════════════════════════════════════════════════════════\n")
}

// ChangeBlock modifies the transaction of a block at the given index
func ChangeBlock(index int, newTransaction string) {
	if index < 0 || index >= len(Blockchain) {
		fmt.Printf("  [ERROR] Block index %d does not exist.\n", index)
		return
	}
	fmt.Printf("\n  [TAMPER] Changing Block #%d transaction...\n", index)
	fmt.Printf("  Old Transaction: %s\n", Blockchain[index].Transaction)
	Blockchain[index].Transaction = newTransaction
	fmt.Printf("  New Transaction: %s\n", Blockchain[index].Transaction)
	fmt.Println("  [WARNING] Block has been tampered! Chain integrity compromised.")
}

// VerifyChain checks that each block's hash is valid and links correctly
func VerifyChain() {
	fmt.Println("\n══════════════════ BLOCKCHAIN VERIFICATION ══════════════════")
	valid := true

	for i, b := range Blockchain {
		// Recalculate the hash using stored fields
		dataToHash := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + b.Timestamp
		recalculatedHash := CalculateHash(dataToHash)

		if b.CurrentHash != recalculatedHash {
			fmt.Printf("  [FAIL] Block #%d hash is INVALID!\n", i)
			fmt.Printf("         Stored Hash      : %s\n", b.CurrentHash)
			fmt.Printf("         Recalculated Hash: %s\n", recalculatedHash)
			valid = false
		} else {
			fmt.Printf("  [OK]   Block #%d hash is valid.\n", i)
		}

		// Verify hash linking (each block's PreviousHash must match prior block's CurrentHash)
		if i > 0 {
			if b.PreviousHash != Blockchain[i-1].CurrentHash {
				fmt.Printf("  [FAIL] Block #%d is NOT linked to Block #%d correctly!\n", i, i-1)
				valid = false
			} else {
				fmt.Printf("  [OK]   Block #%d correctly links to Block #%d.\n", i, i-1)
			}
		}
	}

	fmt.Println("──────────────────────────────────────────────────────────────")
	if valid {
		fmt.Println("  RESULT: ✓ Blockchain is VALID and untampered.")
	} else {
		fmt.Println("  RESULT: ✗ Blockchain INTEGRITY COMPROMISED — tampering detected!")
	}
	fmt.Println("═══════════════════════════════════════════════════════════════\n")
}
