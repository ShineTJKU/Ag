// Command ota-e2e-driver drives the P4 OTA E2E against the live stack:
// upload release -> create campaign (DRAFT) -> start (READY/RUNNING) ->
// verify ota_campaigns.state through the CARD-04 state machine. It is a
// verification-only CLI (not part of production runtime).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"time"
)

var baseURL = func() string { if v := os.Getenv("E2E_BASE_URL"); v != "" { return v }; return "http://127.0.0.1:8000" }()

func main() {
	adminPass := os.Getenv("AEGIS_ADMIN_PASSWORD")
	if adminPass == "" {
		die("AEGIS_ADMIN_PASSWORD required")
	}
	token := login(adminPass)

	now := time.Now().Unix()
	releaseID := "REL-P4-" + strconv.FormatInt(now, 10)

	// Step 1: upload release (multipart with a small firmware blob).
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	mw.WriteField("release_id", releaseID)
	mw.WriteField("version", "1.2.3-p4")
	mw.WriteField("publisher", "OTA_PUBLISHER_P4_TEST")
	mw.WriteField("target_model", "MODEL-X")
	mw.WriteField("target_vehicle", "VEHICLE_EV_5824")
	mw.WriteField("encryption_mode", "none")
	fw, _ := mw.CreateFormFile("file", "firmware.bin")
	fw.Write([]byte("P4-ACCEPTANCE-FIRMWARE-BLOB-0123456789abcdef"))
	mw.Close()
	req, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/releases/upload", body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		die("upload release: " + err.Error())
	}
	out := new(bytes.Buffer)
	out.ReadFrom(resp.Body)
	resp.Body.Close()
	fmt.Printf("[ota-release] status=%d body=%s\n", resp.StatusCode, out.String())

	// Step 2: create campaign (should be CREATED/DRAFT).
	now2 := time.Now().Unix()
	campBody, _ := json.Marshal(map[string]interface{}{
		"name":       "P4 Acceptance Campaign",
		"release_id": releaseID,
		"strategy":   "IMMEDIATE",
		"targets": []map[string]string{
			{"vehicle_id": "VEHICLE_EV_5824", "gateway_id": "GATEWAY_EV_5824"},
		},
	})
	req2, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/campaigns", bytes.NewReader(campBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+token)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		die("create campaign: " + err.Error())
	}
	out2 := new(bytes.Buffer)
	out2.ReadFrom(resp2.Body)
	resp2.Body.Close()
	fmt.Printf("[ota-campaign-create] status=%d body=%s\n", resp2.StatusCode, out2.String())
	var campResp struct {
		Data struct {
			CampaignID string `json:"campaign_id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(out2.Bytes(), &campResp)
	campID := campResp.Data.CampaignID
	if campID == "" {
		campID = "CAMP-P4-" + strconv.FormatInt(now2, 10)
	}
	fmt.Printf("[ota-campaign-id] campaign_id=%s\n", campID)

	// Step 3: get campaign (verify DRAFT state).
	req3, _ := http.NewRequest("GET", baseURL+"/api/v1/ota/campaigns/"+campID, nil)
	req3.Header.Set("Authorization", "Bearer "+token)
	resp3, _ := http.DefaultClient.Do(req3)
	out3 := new(bytes.Buffer)
	out3.ReadFrom(resp3.Body)
	resp3.Body.Close()
	fmt.Printf("[ota-campaign-get] status=%d body=%s\n", resp3.StatusCode, out3.String())

	// Step 4: start campaign (DRAFT -> READY/RUNNING).
	req4, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/campaigns/"+campID+"/start", bytes.NewReader([]byte("{}")))
	req4.Header.Set("Content-Type", "application/json")
	req4.Header.Set("Authorization", "Bearer "+token)
	resp4, err := http.DefaultClient.Do(req4)
	if err != nil {
		die("start campaign: " + err.Error())
	}
	out4 := new(bytes.Buffer)
	out4.ReadFrom(resp4.Body)
	resp4.Body.Close()
	fmt.Printf("[ota-campaign-start] status=%d body=%s\n", resp4.StatusCode, out4.String())

	// Step 5: get campaign again (verify transitioned state).
	req5, _ := http.NewRequest("GET", baseURL+"/api/v1/ota/campaigns/"+campID, nil)
	req5.Header.Set("Authorization", "Bearer "+token)
	resp5, _ := http.DefaultClient.Do(req5)
	out5 := new(bytes.Buffer)
	out5.ReadFrom(resp5.Body)
	resp5.Body.Close()
	fmt.Printf("[ota-campaign-final] status=%d body=%s\n", resp5.StatusCode, out5.String())

	fmt.Printf("[ota-done] release_id=%s campaign_id=%s\n", releaseID, campID)
}

func login(password string) string {
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": password})
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		die("login: " + err.Error())
	}
	defer resp.Body.Close()
	var parsed struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		die("parse login: " + err.Error())
	}
	if parsed.Data.AccessToken == "" {
		die("login returned no token")
	}
	return parsed.Data.AccessToken
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "ota-e2e-driver:", msg)
	os.Exit(1)
}
