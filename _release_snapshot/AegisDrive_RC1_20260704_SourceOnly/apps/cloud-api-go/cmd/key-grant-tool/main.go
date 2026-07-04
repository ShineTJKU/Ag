package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/protocol"
)

func main() {
	baseURL := "http://localhost:8000"
	releaseID := "RELEASE_OTA_001"
	vehicleID := "VEHICLE_OTA_001"
	gatewayID := "GATEWAY_OTA_001"

	// Load saved private key
	keyJSON, err := os.ReadFile("runtime/tmp/ota_verify_key.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "read key file:", err)
		os.Exit(1)
	}
	var keyData struct {
		D string `json:"d_b64"`
		X string `json:"x_b64"`
		Y string `json:"y_b64"`
	}
	if err := json.Unmarshal(keyJSON, &keyData); err != nil {
		fmt.Fprintln(os.Stderr, "parse key:", err)
		os.Exit(1)
	}
	dBytes, _ := base64.StdEncoding.DecodeString(keyData.D)
	xBytes, _ := base64.StdEncoding.DecodeString(keyData.X)
	yBytes, _ := base64.StdEncoding.DecodeString(keyData.Y)
	priv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(xBytes), Y: new(big.Int).SetBytes(yBytes)},
		D:         new(big.Int).SetBytes(dBytes),
	}

	// Build key-grant request body
	body := map[string]string{"vehicle_id": vehicleID, "gateway_id": gatewayID}
	bodyBytes, _ := json.Marshal(body)
	bodyHash := protocol.SHA256Hex(bodyBytes)

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceBytes := make([]byte, 16)
	cryptoRand(nonceBytes)
	nonce := hex.EncodeToString(nonceBytes)

	path := fmt.Sprintf("/api/v1/ota/releases/%s/key-grant", releaseID)
	signingBase := protocol.RequestSigningBase("POST", path, bodyHash, vehicleID, gatewayID, gatewayID, timestamp, nonce)
	sig, err := crypto.SignGatewaySignature(priv, signingBase)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}

	req, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(protocol.HeaderVehicleID, vehicleID)
	req.Header.Set(protocol.HeaderGatewayID, gatewayID)
	req.Header.Set(protocol.HeaderIdentityID, gatewayID)
	req.Header.Set(protocol.HeaderTimestamp, timestamp)
	req.Header.Set(protocol.HeaderNonce, nonce)
	req.Header.Set(protocol.HeaderSignature, sig)
	req.Header.Set(protocol.HeaderSigAlgorithm, "ECDSA-P256-SHA256")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, "http:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Response: %s\n", string(respBody))
}

func cryptoRand(b []byte) {
	// avoid importing crypto/rand just for Read; use sha256-based PRNG seeded by time
	seed := fmt.Sprintf("%d", time.Now().UnixNano())
	h := sha256.Sum256([]byte(seed))
	for i := 0; i < len(b) && i < len(h); i++ {
		b[i] = h[i]
	}
}
