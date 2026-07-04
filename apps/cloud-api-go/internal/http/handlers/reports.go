package handlers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// reportMeta holds metadata parsed from a report markdown file.
type reportMeta struct {
	Name        string `json:"name"`
	ReportID    string `json:"report_id"`
	ReleaseID   string `json:"release_id"`
	Verdict     string `json:"verdict"`
	Status      string `json:"status"`
	Date        string `json:"date"`
	TxHash      string `json:"tx_hash,omitempty"`
	BlockNumber string `json:"block_number,omitempty"`
	Checks      int    `json:"checks"`
	Passed      int    `json:"passed"`
}

// testRun describes a single test run entry.
type testRun struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Checks      int    `json:"checks"`
	Passed      int    `json:"passed"`
	Failed      int    `json:"failed"`
	Partial     int    `json:"partial"`
	Skipped     int    `json:"skipped"`
	ReportPath  string `json:"report_path,omitempty"`
	EvidencePath string `json:"evidence_path,omitempty"`
}

var (
	reportIDRe = regexp.MustCompile(`\*\*Report ID:\*\*\s*(.+)`)
	releaseRe  = regexp.MustCompile(`\*\*Release:\*\*\s*(.+)`)
	verdictRe  = regexp.MustCompile(`\*\*(?:Overall )?Verdict:\*\*\s*\*{0,2}(\S+)`)
	statusRe   = regexp.MustCompile(`\*\*Status:\*\*\s*(.+)`)
	dateRe     = regexp.MustCompile(`\*\*Date:\*\*\s*(.+)`)
	txHashRe   = regexp.MustCompile(`tx_hash:\s*(\S+)`)
	blockNumRe = regexp.MustCompile(`block_number:\s*(\S+)`)
	checkRowRe = regexp.MustCompile(`\|\s*(?:GO-FINAL|GO-CLOUD)-\d+\s*\|\s*[^|]+\|\s*(\w+)`)
)

// ListTestRuns returns a list of test runs derived from actual report data.
func (h *Handlers) ListTestRuns(w http.ResponseWriter, r *http.Request) {
	dirs := candidateTestRunDirs(h.Config.ReportsDir)
	runs, sources := readTestRunSummaries(dirs)
	status := "EMPTY"
	if len(runs) > 0 {
		status = "PASS"
		for _, run := range runs {
			if run.Status == "FAIL" {
				status = "FAIL"
				break
			}
			if run.Status == "PARTIAL" || run.Status == "SKIPPED" || run.Status == "EMPTY" {
				status = "PARTIAL"
			}
		}
	}

	response.Success(w, r, map[string]interface{}{
		"status":      status,
		"runs":        runs,
		"source_dirs": sources,
	})
}

// LatestReport reads all .md files from the configured reports directory,
// parses key metadata fields, and returns a list of report summaries.
func (h *Handlers) LatestReport(w http.ResponseWriter, r *http.Request) {
	dir := h.Config.ReportsDir
	if dir == "" {
		dir = "reports/GO_FINAL"
	}

	reports, err := readReportMetas(dir)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "REPORT_DIR_ERROR",
			fmt.Sprintf("failed to read reports directory %q: %v", dir, err))
		return
	}

	if len(reports) == 0 {
		reports = []reportMeta{}
	}

	response.Success(w, r, map[string]interface{}{
		"reports": reports,
	})
}

// GetReportFile returns the raw content of a specific report file by filename.
func (h *Handlers) GetReportFile(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	dir := h.Config.ReportsDir
	if dir == "" {
		dir = "reports/GO_FINAL"
	}

	// Prevent path traversal attacks
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." || !strings.HasSuffix(filename, ".md") {
		response.Error(w, r, http.StatusBadRequest, "INVALID_FILENAME",
			"filename must be a valid .md report name")
		return
	}

	filePath := filepath.Join(dir, filename)

	content, err := os.ReadFile(filePath)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "REPORT_FILE_NOT_FOUND",
			fmt.Sprintf("report file %q not found in %q", filename, dir))
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(content)
}

// readReportMetas scans the directory for .md files, parses each one,
// and returns a sorted slice of report metadata.
func readReportMetas(dir string) ([]reportMeta, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var reports []reportMeta
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		meta := parseReportFile(filepath.Join(dir, entry.Name()))
		if meta.Name == "" {
			meta.Name = entry.Name()
		}
		reports = append(reports, meta)
	}

	sort.Slice(reports, func(i, j int) bool {
		return reports[i].Name < reports[j].Name
	})

	return reports, nil
}

// parseReportFile reads a markdown report file and extracts metadata using
// regex patterns matching the report header convention.
func parseReportFile(path string) reportMeta {
	meta := reportMeta{Name: filepath.Base(path)}

	f, err := os.Open(path)
	if err != nil {
		return meta
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	// Limit to first 200 lines for metadata extraction
	maxLines := 200
	matched := 0
	for scanner.Scan() && maxLines > 0 {
		line := scanner.Text()
		maxLines--

		if m := reportIDRe.FindStringSubmatch(line); m != nil {
			meta.ReportID = strings.TrimSpace(m[1])
			matched++
		}
		if m := releaseRe.FindStringSubmatch(line); m != nil {
			meta.ReleaseID = strings.TrimSpace(m[1])
			matched++
		}
		if m := verdictRe.FindStringSubmatch(line); m != nil {
			meta.Verdict = strings.TrimSpace(m[1])
			matched++
		}
		if meta.Status == "" {
			if m := statusRe.FindStringSubmatch(line); m != nil {
				meta.Status = strings.TrimSpace(m[1])
				matched++
			}
		}
		if m := dateRe.FindStringSubmatch(line); m != nil {
			meta.Date = strings.TrimSpace(m[1])
			matched++
		}
		if m := txHashRe.FindStringSubmatch(line); m != nil {
			meta.TxHash = strings.TrimSpace(m[1])
			matched++
		}
		if m := blockNumRe.FindStringSubmatch(line); m != nil {
			meta.BlockNumber = strings.TrimSpace(m[1])
			matched++
		}
		// Count check table rows for PASS/FAIL/PARTIAL verdicts
		if m := checkRowRe.FindStringSubmatch(line); m != nil {
			result := strings.TrimSpace(m[1])
			meta.Checks++
			if result == "PASS" {
				meta.Passed++
			}
		}
	}

	_ = matched
	return meta
}

func candidateTestRunDirs(reportsDir string) []string {
	candidates := []string{
		filepath.Join("reports", "test-runs"),
	}
	if reportsDir != "" {
		candidates = append(candidates,
			filepath.Join(reportsDir, "test-runs"),
			filepath.Join(filepath.Dir(reportsDir), "test-runs"),
		)
		if filepath.Base(reportsDir) == "test-runs" {
			candidates = append(candidates, reportsDir)
		}
	}

	seen := map[string]bool{}
	out := []string{}
	for _, dir := range candidates {
		clean := filepath.Clean(dir)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

func readTestRunSummaries(dirs []string) ([]testRun, []string) {
	type summaryResult struct {
		Status string `json:"status"`
	}
	type summaryFile struct {
		RunID   string          `json:"run_id"`
		Status  string          `json:"status"`
		Results []summaryResult `json:"results"`
	}

	runs := []testRun{}
	sources := []string{}
	seenRuns := map[string]bool{}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		sources = append(sources, filepath.ToSlash(dir))
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			runDir := filepath.Join(dir, entry.Name())
			summaryPath := filepath.Join(runDir, "summary.json")
			content, err := os.ReadFile(summaryPath)
			if err != nil {
				continue
			}
			var summary summaryFile
			if err := json.Unmarshal(content, &summary); err != nil {
				continue
			}
			name := summary.RunID
			if name == "" {
				name = entry.Name()
			}
			if seenRuns[name] {
				continue
			}
			seenRuns[name] = true

			run := testRun{
				Name:         name,
				Status:       normalizeRunStatus(summary.Status),
				ReportPath:   filepath.ToSlash(filepath.Join(runDir, "summary.md")),
				EvidencePath: filepath.ToSlash(filepath.Join(runDir, "evidence_records.json")),
			}
			for _, result := range summary.Results {
				run.Checks++
				switch strings.ToUpper(result.Status) {
				case "PASS":
					run.Passed++
				case "FAIL":
					run.Failed++
				case "PARTIAL":
					run.Partial++
				case "SKIPPED":
					run.Skipped++
				}
			}
			if run.Status == "" {
				run.Status = deriveRunStatus(run)
			}
			runs = append(runs, run)
		}
	}

	sort.Slice(runs, func(i, j int) bool {
		return runs[i].Name > runs[j].Name
	})
	return runs, sources
}

func normalizeRunStatus(status string) string {
	switch strings.ToUpper(status) {
	case "PASS", "FAIL", "PARTIAL", "SKIPPED", "EMPTY":
		return strings.ToUpper(status)
	default:
		return ""
	}
}

func deriveRunStatus(run testRun) string {
	if run.Failed > 0 {
		return "FAIL"
	}
	if run.Partial > 0 || run.Skipped > 0 {
		return "PARTIAL"
	}
	if run.Checks == 0 {
		return "EMPTY"
	}
	return "PASS"
}
