// verify-onchain-merkle is a one-shot CLI that queries the on-chain
// GatewayEvidenceAnchorRegistry and compares the stored merkleRoot for each
// anchored batch against the DB merkle_root.
//
// Usage:
//   go run -buildvcs=false ./cmd/verify-onchain-merkle
//
// Environment (defaults match platform.local.env / docker host port 8545):
//   CHAIN_RPC_URL       (default http://127.0.0.1:8545)
//   CHAIN_ID            (default 20261209)
//   ANCHOR_SIGNER_PRIVATE_KEY (default dev key)
//   MYSQL_DSN           (default aegisdrive_app:...@tcp(127.0.0.1:3307)/aegisdrive)
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/chain"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rpc := env("CHAIN_RPC_URL", "http://127.0.0.1:8545")
	chainID := int64(20261209)
	fmt.Sscanf(env("CHAIN_ID", "20261209"), "%d", &chainID)
	signerKey := env("ANCHOR_SIGNER_PRIVATE_KEY", "59c6995e998f97a5a0044976f6a5f2d2b2a6a3e7b6b61d97521116db0c5e7a5b")
	dsn := env("MYSQL_DSN", "aegisdrive_app:aegisdrive_local_dev_password@tcp(127.0.0.1:3307)/aegisdrive?parseTime=true")

	client, err := chain.NewClient(rpc, chainID, signerKey)
	if err != nil {
		log.Fatalf("chain.NewClient: %v", err)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx, `
		SELECT batch_id, merkle_root, status, tx_hash, block_number
		FROM evidence_batches
		WHERE status = 'ANCHORED' AND merkle_root IS NOT NULL AND merkle_root != ''
		ORDER BY id ASC
	`)
	if err != nil {
		log.Fatalf("query batches: %v", err)
	}
	defer rows.Close()

	type rec struct {
		BatchID        string
		MerkleRoot     string
		Status         string
		TxHash         sql.NullString
		BlockNumber    sql.NullInt64
		OnChainRoot    string
		OnChainPrev    string
		Match          bool
		VerifyExists   bool
		Err            string
	}
	var recs []rec

	for rows.Next() {
		var r rec
		if err := rows.Scan(&r.BatchID, &r.MerkleRoot, &r.Status, &r.TxHash, &r.BlockNumber); err != nil {
			log.Fatalf("scan: %v", err)
		}
		recs = append(recs, r)
	}
	if err := rows.Err(); err != nil {
		log.Fatalf("rows.Err: %v", err)
	}

	if len(recs) == 0 {
		fmt.Println("No ANCHORED batches with non-empty merkle_root found.")
		return
	}

	fmt.Printf("%-50s | %-12s | %-8s | %s\n", "BATCH_ID", "DB_MERKLE", "MATCH", "VERIFY_EXISTS")
	allOK := true
	for i := range recs {
		r := &recs[i]
		onChainRoot, onChainPrev, err := client.GetBatchOnChain(ctx, r.BatchID)
		if err != nil {
			r.Err = err.Error()
			fmt.Printf("%-50s | %.12s | ERROR   | -\n  error: %s\n",
				r.BatchID, r.MerkleRoot, r.Err)
			allOK = false
			continue
		}
		r.OnChainRoot = onChainRoot
		r.OnChainPrev = onChainPrev
		r.Match = (onChainRoot == r.MerkleRoot)

		verifyExists, err := client.VerifyBatchExistsOnChain(ctx, r.BatchID, r.MerkleRoot)
		if err != nil {
			r.Err = err.Error()
			fmt.Printf("%-50s | %.12s | ERROR   | -\n  error: %s\n",
				r.BatchID, r.MerkleRoot, r.Err)
			allOK = false
			continue
		}
		r.VerifyExists = verifyExists

		matchStr := "MISMATCH"
		if r.Match {
			matchStr = "MATCH"
		}
		existsStr := "false"
		if r.VerifyExists {
			existsStr = "true"
		}
		fmt.Printf("%-50s | %.12s | %-8s | %s\n",
			r.BatchID, r.MerkleRoot, matchStr, existsStr)

		if !r.Match {
			fmt.Printf("  onChainRoot=%s\n  dbMerkleRoot=%s\n", onChainRoot, r.MerkleRoot)
			allOK = false
		}
		if !r.VerifyExists {
			allOK = false
		}
	}

	fmt.Println()
	if allOK {
		fmt.Printf("RESULT: ALL %d ANCHORED batches match on-chain merkle_root and VerifyBatchExistsOnChain=true\n", len(recs))
		os.Exit(0)
	}
	fmt.Printf("RESULT: FAILURES detected across %d batches\n", len(recs))
	os.Exit(1)
}
