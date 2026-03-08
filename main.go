package main

import (
	"fmt"
	"assignment01bca_1600/assignment01bca"
)

func main() {
	fmt.Println("\n╔═══════════════════════════════════════════════════════════════╗")
	fmt.Println("║           SIMPLE BLOCKCHAIN - ROLL NO: 1600                  ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════════╝")

	// ─── Genesis Block ───────────────────────────────────────────────
	// Transaction = 'Genesis Block - RollNo'
	// Nonce = Sum of digits of roll number: 1+6+0+0 = 7
	genesisNonce := 1 + 6 + 0 + 0 // = 7
	assignment01bca.NewBlock("Genesis Block - 1600", genesisNonce, "0")

	// ─── Block 1 ─────────────────────────────────────────────────────
	// Includes last 3 digits of roll number (600) in the transaction
	prevHash1 := assignment01bca.Blockchain[0].CurrentHash
	assignment01bca.NewBlock("Alice sends 600 coins to Bob [TxID-600]", 42, prevHash1)

	// ─── Block 2 ─────────────────────────────────────────────────────
	prevHash2 := assignment01bca.Blockchain[1].CurrentHash
	assignment01bca.NewBlock("Bob sends 200 coins to Charlie", 85, prevHash2)

	// ─── Block 3 ─────────────────────────────────────────────────────
	prevHash3 := assignment01bca.Blockchain[2].CurrentHash
	assignment01bca.NewBlock("Charlie sends 100 coins to Dave", 13, prevHash3)

	// ─── Step 1: Print the blockchain ────────────────────────────────
	fmt.Println("\n>>> STEP 1: Listing all blocks in the blockchain...")
	assignment01bca.ListBlocks()

	// ─── Step 2: Verify the chain (should be valid) ──────────────────
	fmt.Println(">>> STEP 2: Verifying blockchain integrity (before tampering)...")
	assignment01bca.VerifyChain()

	// ─── Step 3: Tamper with Block 1 ─────────────────────────────────
	fmt.Println(">>> STEP 3: Tampering with Block #1...")
	assignment01bca.ChangeBlock(1, "Eve sends 999 coins to Mallory [FRAUDULENT]")

	// ─── Step 4: Verify again (should detect tampering) ──────────────
	fmt.Println("\n>>> STEP 4: Verifying blockchain integrity (after tampering)...")
	assignment01bca.VerifyChain()
}
