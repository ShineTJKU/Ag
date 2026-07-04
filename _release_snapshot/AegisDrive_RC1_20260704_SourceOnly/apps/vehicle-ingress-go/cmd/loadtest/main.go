// Command loadtest is a real concurrent load generator for the vehicle-ingress
// HTTP API. It signs compliant envelopes (HMAC + canonical payload hash) and
// fires them at /vehicle/messages/batch from N goroutines, then reports
// throughput, p50/p95/p99 latency, and error breakdown.
//
// This is the P4-4 deliverable: prior to this, the project had only PowerShell
// scripts that issued sequential requests, which cannot surface concurrency
// bugs (race conditions, DB lock contention, rate-limiter skew).
//
// Usage:
//
//	go run ./cmd/loadtest -target http://127.0.0.1:8010 \
//	    -gateway GATEWAY_001 -vehicle VEHICLE_001 -secret $INGRESS_HMAC_SECRET \
//	    -workers 50 -duration 30s -rate 200
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type envelope struct {
	EnvelopeVersion string          `json:"envelope_version"`
	MessageID       string          `json:"message_id"`
	IdempotencyKey  string          `json:"idempotency_key"`
	FlowID          string          `json:"flow_id"`
	RequestID       string          `json:"request_id"`
	CorrelationID   string          `json:"correlation_id"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	BootID          string          `json:"boot_id"`
	Seq             int64           `json:"seq"`
	Nonce           string          `json:"nonce"`
	Timestamp       int64           `json:"timestamp"`
	EventType       string          `json:"event_type"`
	PayloadHash     string          `json:"payload_hash"`
	Signature       string          `json:"signature"`
	KeyVersion      string          `json:"key_version"`
	PolicyVersion   string          `json:"policy_version"`
	Payload         json.RawMessage `json:"payload"`
}

const envelopeVersion = "aegisdrive.vehicle.v1"

type batchBody struct {
	Messages []envelope `json:"messages"`
}

type result struct {
	statusCode int
	latency    time.Duration
	err        error
}

func main() {
	target := flag.String("target", "http://127.0.0.1:8010", "vehicle-ingress base URL")
	gatewayID := flag.String("gateway", "GATEWAY_001", "gateway_id for test envelopes")
	vehicleID := flag.String("vehicle", "VEHICLE_001", "vehicle_id for test envelopes")
	secret := flag.String("secret", "", "HMAC secret (required)")
	keyVersion := flag.String("keyversion", "kv-1", "key_version for signatures")
	workers := flag.Int("workers", 10, "concurrent worker goroutines")
	duration := flag.Duration("duration", 10*time.Second, "test duration")
	rate := flag.Int("rate", 0, "max requests per second (0 = unlimited)")
	batchSize := flag.Int("batch", 1, "envelopes per batch request")
	flag.Parse()

	if *secret == "" {
		*secret = os.Getenv("INGRESS_HMAC_SECRET")
	}
	if *secret == "" {
		log.Fatal("-secret or INGRESS_HMAC_SECRET env var is required")
	}
	if *workers <= 0 || *batchSize <= 0 {
		log.Fatal("-workers and -batch must be positive")
	}

	log.Printf("loadtest: target=%s workers=%d duration=%s rate=%d/s batch=%d",
		*target, *workers, *duration, *rate, *batchSize)

	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	var (
		total    int64
		success  int64
		errors   int64
		statuses = map[int]int64{}
		results  []result
		mu       sync.Mutex
		wg       sync.WaitGroup
	)

	// Rate limiter: token bucket. If rate <= 0, no throttling.
	var tokens chan struct{}
	if *rate > 0 {
		tokens = make(chan struct{}, *rate)
		for i := 0; i < *rate; i++ {
			tokens <- struct{}{}
		}
		go func() {
			ticker := time.NewTicker(time.Second / time.Duration(*rate))
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case tokens <- struct{}{}:
				}
			}
		}()
	}

	client := &http.Client{Timeout: 15 * time.Second}
	seqCounter := int64(0)

	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}
				if tokens != nil {
					select {
					case <-tokens:
					case <-ctx.Done():
						return
					}
				}

				batch := make([]envelope, *batchSize)
				for i := 0; i < *batchSize; i++ {
					seq := atomic.AddInt64(&seqCounter, 1)
					batch[i] = buildEnvelope(*gatewayID, *vehicleID, *keyVersion, seq, *secret)
				}
				body, _ := json.Marshal(batchBody{Messages: batch})

				start := time.Now()
				resp, err := client.Post(*target+"/vehicle/messages/batch", "application/json", bytes.NewReader(body))
				latency := time.Since(start)

				r := result{latency: latency, err: err}
				if err != nil {
					atomic.AddInt64(&errors, 1)
				} else {
					r.statusCode = resp.StatusCode
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						atomic.AddInt64(&success, 1)
					} else {
						atomic.AddInt64(&errors, 1)
					}
					_, _ = io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}
				atomic.AddInt64(&total, 1)

				mu.Lock()
				results = append(results, r)
				statuses[r.statusCode]++
				mu.Unlock()
			}
		}(w)
	}

	wg.Wait()

	report(total, success, errors, results, statuses, *duration)
}

func buildEnvelope(gatewayID, vehicleID, keyVersion string, seq int64, secret string) envelope {
	msgID := fmt.Sprintf("msg-%d-%d", seq, rand.Int63())
	idem := fmt.Sprintf("idem-%d-%d", seq, rand.Int63())
	nonce := fmt.Sprintf("nonce-%d", seq)
	now := time.Now().UTC().Unix()

	payload, _ := json.Marshal(map[string]interface{}{
		"vehicle_id": vehicleID,
		"gateway_id": gatewayID,
		"source_id":  vehicleID,
		"seq":        seq,
		"timestamp":  now,
	})

	payloadHash := "sha256:" + hashHex(payload)

	e := envelope{
		EnvelopeVersion: envelopeVersion,
		MessageID:       msgID,
		IdempotencyKey:  idem,
		FlowID:          "loadtest-flow",
		RequestID:       msgID,
		CorrelationID:   msgID,
		VehicleID:       vehicleID,
		GatewayID:       gatewayID,
		BootID:          "loadtest-boot-1",
		Seq:             seq,
		Nonce:           nonce,
		Timestamp:       now,
		EventType:       "TELEMETRY_BATCH",
		PayloadHash:     payloadHash,
		KeyVersion:      keyVersion,
		PolicyVersion:   "aegisdrive-vehicle-ingress-v1",
		Payload:         payload,
	}
	e.Signature = signEnvelope(e, secret)
	return e
}

// signEnvelope computes the HMAC-SHA256 signature over the canonical signing
// base, matching the format expected by protocol.VerifyHMAC.
func signEnvelope(e envelope, secret string) string {
	base := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%d|%s|%d|%s|%s|%s",
		e.EnvelopeVersion, e.MessageID, e.IdempotencyKey, e.FlowID,
		e.RequestID, e.CorrelationID, e.VehicleID, e.GatewayID,
		e.Seq, e.Nonce, e.Timestamp, e.EventType, e.PayloadHash, e.KeyVersion)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(base))
	return "hmac-sha256:" + hex.EncodeToString(mac.Sum(nil))
}

func hashHex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func report(total, success, errors int64, results []result, statuses map[int]int64, duration time.Duration) {
	if len(results) == 0 {
		log.Print("no results collected")
		return
	}

	sort.Slice(results, func(i, j int) bool { return results[i].latency < results[j].latency })
	latencies := make([]time.Duration, len(results))
	for i, r := range results {
		latencies[i] = r.latency
	}

	pct := func(p float64) time.Duration {
		idx := int(float64(len(latencies)-1) * p)
		return latencies[idx]
	}

	rps := float64(total) / duration.Seconds()

	fmt.Println("\n=== Load Test Report ===")
	fmt.Printf("Duration:        %s\n", duration)
	fmt.Printf("Total requests:  %d\n", total)
	fmt.Printf("Successful:      %d\n", success)
	fmt.Printf("Errors:          %d\n", errors)
	fmt.Printf("Throughput:      %.1f req/s\n", rps)
	fmt.Printf("Latency p50:     %s\n", pct(0.50))
	fmt.Printf("Latency p95:     %s\n", pct(0.95))
	fmt.Printf("Latency p99:     %s\n", pct(0.99))
	fmt.Printf("Latency max:     %s\n", latencies[len(latencies)-1])
	fmt.Println("\nStatus code distribution:")
	codes := make([]int, 0, len(statuses))
	for code := range statuses {
		codes = append(codes, code)
	}
	sort.Ints(codes)
	for _, code := range codes {
		fmt.Printf("  %d: %d\n", code, statuses[code])
	}
}
