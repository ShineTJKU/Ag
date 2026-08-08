package main

import (
	"context"
	"crypto/ecdsa"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"
	_ "github.com/go-sql-driver/mysql"
	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/projection"
	"aegisdrive/cloud-workers-go/internal/projectioningest"
)

func main() {
	besu := flag.String("besu", "http://127.0.0.1:8555", "Besu RPC")
	chainID := flag.Int64("chain-id", 20261209, "chain id")
	keyHex := flag.String("signer-key", "", "funded signer key (0x hex)")
	addr := flag.String("contract", "0x92814f57521ba6b6ed2603af5a6114bef2670181", "OtaAccessGrantRegistry")
	dsn := flag.String("dsn", "", "MySQL DSN")
	grantID := flag.String("grant-id", "P07-GRANT-001", "grant id (subject)")
	flag.Parse()
	if *keyHex == "" { log.Fatal("-signer-key required") }
	if *dsn == "" { log.Fatal("-dsn required") }
	*keyHex = strings.TrimPrefix(*keyHex, "0x")
	*addr = strings.ToLower(*addr)
	logger := log.New(os.Stdout, "[demo] ", log.LstdFlags)
	ctx := context.Background()
	priv, err := chain.HexToECDSA(*keyHex)
	if err != nil { log.Fatal(err) }
	signer := addrFromPriv(priv)
	logger.Printf("signer=%s contract=%s chain=%d", signer, *addr, *chainID)
	code := rpcString(*besu, "eth_getCode", []interface{}{*addr, "latest"})
	if code == "" || strings.TrimPrefix(strings.TrimPrefix(code, "0x"), "0X") == "" {
		logger.Fatalf("eth_getCode(%s) empty - contract not on chain (D4 fail-closed)", *addr)
	}
	logger.Printf("eth_getCode non-empty len=%d (D4 OK)", len(code))
	grantTx, grantBlock := sendCall(ctx, *besu, *chainID, priv, signer, *addr, "grantAccess(string,string,string,uint256)", []string{*grantID, "FW-OTA-7", "VEH-42"}, []uint64{0}, nil, nil, logger)
	logger.Printf("AccessGranted tx=%s block=%d", grantTx, grantBlock)
	revokeTx, revokeBlock := sendCall(ctx, *besu, *chainID, priv, signer, *addr, "revokeAccess(string,string,string)", []string{*grantID, "key-compromised", "audit-evt-001"}, nil, nil, nil, logger)
	logger.Printf("AccessRevoked tx=%s block=%d", revokeTx, revokeBlock)
	finalityDepth := uint64(1)
	if err := waitFinality(ctx, *besu, revokeBlock, finalityDepth, logger); err != nil { log.Fatal(err) }
	logger.Printf("revoke block %d is QBFT-final (buried >= %d)", revokeBlock, finalityDepth)
	db, err := sql.Open("mysql", *dsn)
	if err != nil { log.Fatal("mysql open:", err) }
	defer db.Close()
	if err := db.Ping(); err != nil { log.Fatal("mysql ping:", err) }
	client, err := chain.NewClient(*besu, *chainID, "")
	if err != nil { log.Fatal("chain client:", err) }
	fromBlock := grantBlock
	if fromBlock > 0 { fromBlock-- }
	src, err := projectioningest.NewBesuLogSource(client, projectioningest.RoutAccessRegistryEvent, uint64(*chainID), *addr, fromBlock, "p07-besu-live", projectioningest.WithFinalityDepth(finalityDepth), projectioningest.WithBlockWindow(8192))
	if err != nil { log.Fatal("besu source:", err) }
	proj := projection.NewProjector(db)
	ing := projectioningest.NewIngestor(proj, src, logger, projectioningest.WithOnce())
	res, err := ing.IngestOnce(ctx)
	if err != nil { log.Fatal("ingest:", err) }
	logger.Printf("ingested projected=%d duplicates=%d events=%d cursor_block=%d", res.Projected, res.Duplicates, res.EventsSeen, res.CursorBlock)
	subjHex := "0x" + hex.EncodeToString(chain.Keccak256([]byte(*grantID)))
	logger.Printf("canonical subject for %s = %s", *grantID, subjHex)
	assertDerived(ctx, db, subjHex, logger)
	st, err := proj.ReadDerivedState(ctx, projection.DomainFoundation, subjHex)
	if err != nil { log.Fatal("read derived:", err) }
	logger.Printf("ReadDerivedState(foundation,%s) = %v", subjHex, st)
	capSt, _ := st["capability_status"].(string)
	if capSt == "REVOKED" {
		logger.Printf("RESULT: next authorization for %s => %s => DENY PASS", *grantID, capSt)
	} else {
		logger.Printf("RESULT: capability_status=%q (expect REVOKED) - DEMO PARTIAL", capSt)
	}
}

func addrFromPriv(priv *ecdsa.PrivateKey) string {
	pubX := priv.PublicKey.X.Bytes(); pubY := priv.PublicKey.Y.Bytes()
	rawPub := make([]byte, 64); copy(rawPub[32-len(pubX):], pubX); copy(rawPub[64-len(pubY):], pubY)
	h := chain.Keccak256(rawPub)
	return "0x" + hex.EncodeToString(h[12:])
}

func sendCall(ctx context.Context, rpc string, chainID int64, priv *ecdsa.PrivateKey, signer, contractAddr, sig string, strArgs []string, uintArgs []uint64, addrArgs, b32Args []string, logger *log.Logger) (string, uint64) {
	data, err := chain.EncodeFunctionCall(sig, strArgs, uintArgs, addrArgs, b32Args)
	if err != nil { log.Fatal("encode call:", err) }
	nonce := rpcUint(rpc, "eth_getTransactionCount", []interface{}{signer, "latest"})
	var to [20]byte
	raw, _ := hex.DecodeString(strings.TrimPrefix(contractAddr, "0x"))
	copy(to[:], raw)
	cid := big.NewInt(chainID)
	gasPrice := uint64(1000000000)
	u := chain.EncodeUnsignedTxRLP(nonce, gasPrice, 6000000, to, big.NewInt(0), data, cid)
	d := chain.Keccak256(u)
	r, s, recID, err := chain.SignEthereum(d, priv)
	if err != nil { log.Fatal("sign:", err) }
	v := new(big.Int).Mul(cid, big.NewInt(2)); v.Add(v, big.NewInt(35)); v.Add(v, big.NewInt(int64(recID)))
	signed := chain.EncodeSignedTxRLP(nonce, gasPrice, 6000000, to, big.NewInt(0), data, v, r, s)
	rawHex := "0x" + hex.EncodeToString(signed)
	txHash := rpcString(rpc, "eth_sendRawTransaction", []interface{}{rawHex})
	logger.Printf("  submitted %s tx=%s nonce=%d", sig, txHash, nonce)
	return waitForReceipt(rpc, txHash, logger)
}

func waitForReceipt(rpc, txHash string, logger *log.Logger) (string, uint64) {
	for i := 0; i < 60; i++ {
		rec := rpcString(rpc, "eth_getTransactionReceipt", []interface{}{txHash})
		if rec != "" && rec != "null" {
			var m map[string]interface{}
			_ = json.Unmarshal([]byte(rec), &m)
			blkHex, _ := m["blockNumber"].(string)
			status, _ := m["status"].(string)
			if status != "" && status != "0x1" { logger.Fatalf("tx %s status=%s (failed)", txHash, status) }
			return txHash, hexToUint(blkHex)
		}
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("tx %s never mined", txHash)
	return "", 0
}

func waitFinality(ctx context.Context, rpc string, block, depth uint64, logger *log.Logger) error {
	for i := 0; i < 60; i++ {
		head := rpcUint(rpc, "eth_blockNumber", nil)
		if head >= block+depth { logger.Printf("  head=%d revokeBlock=%d buried=%d", head, block, head-block); return nil }
		if err := ctx.Err(); err != nil { return err }
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("finality not reached for block %d", block)
}

func assertDerived(ctx context.Context, db *sql.DB, subject string, logger *log.Logger) {
	var stateJSON string
	err := db.QueryRowContext(ctx, "SELECT derived_state_json FROM chain_projection_state WHERE domain=? AND subject_id=?", string(projection.DomainFoundation), subject).Scan(&stateJSON)
	if err != nil { log.Fatalf("chain_projection_state row missing for %s: %v", subject, err) }
	logger.Printf("MySQL chain_projection_state[%s] = %s", subject, stateJSON)
	if !strings.Contains(stateJSON, "REVOKED") { log.Fatalf("assert fail: %s state does not carry REVOKED: %s", subject, stateJSON) }
	logger.Printf("assert OK: MySQL derived state carries REVOKED")
}

func rpcString(url, method string, params []interface{}) string {
	b := rpcPost(url, method, params)
	type raw struct {
		Result json.RawMessage `json:"result"`
		Err    *struct{ Message string `json:"message"` } `json:"error"`
	}
	var r raw
	_ = json.Unmarshal(b, &r)
	if r.Err != nil { return "" }
	return strings.Trim(string(r.Result), "\"")
}

func rpcUint(url, method string, params []interface{}) uint64 {
	b := rpcPost(url, method, params)
	var r struct{ Result string `json:"result"` }
	_ = json.Unmarshal(b, &r)
	return hexToUint(r.Result)
}

func rpcPost(url, method string, params []interface{}) []byte {
	req := map[string]interface{}{"jsonrpc": "2.0", "method": method, "params": params, "id": 1}
	body, _ := json.Marshal(req)
	c := &http.Client{Timeout: 30 * time.Second}
	res, err := c.Post(url, "application/json", strings.NewReader(string(body)))
	if err != nil { return nil }
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return b
}

func hexToUint(s string) uint64 {
	s = strings.TrimPrefix(s, "0x")
	n := new(big.Int); n.SetString(s, 16)
	return n.Uint64()
}
