package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/yourteam/apidoc/internal/diff"
	"github.com/yourteam/apidoc/internal/mock"
	"github.com/yourteam/apidoc/internal/model"
	"github.com/yourteam/apidoc/internal/openapi"
	"github.com/yourteam/apidoc/internal/parser"
	"github.com/yourteam/apidoc/internal/renderer"
	"github.com/yourteam/apidoc/internal/watch"
)

type Daemon struct {
	project       *model.Project
	parser        *parser.Parser
	openapiBuilder *openapi.Builder
	diffDetector  *diff.DiffDetector
	watch         *watch.Watcher
	mockServer    *mock.MockServer
	mu            sync.RWMutex

	lastScanResult *model.ScanResult
	lastDiffResult *diff.DiffResult
	lastStats      *model.Stats
	lastOpenAPI    *openapi.OpenAPI
	mockPort       int
	mockRunning    bool
}

func New(project *model.Project) (*Daemon, error) {
	if project.ScanDir == "" {
		project.ScanDir = "."
	}
	if project.Name == "" {
		project.Name = "API Documentation"
	}
	if project.Version == "" {
		project.Version = "1.0.0"
	}
	if project.BasePath == "" {
		project.BasePath = "/api"
	}

	d := &Daemon{
		project:        project,
		parser:         parser.New(),
		openapiBuilder: openapi.NewBuilder(project),
		diffDetector:   diff.NewDetector(),
		mockPort:       getEnvInt("MOCK_PORT", 8081),
	}

	return d, nil
}

func (d *Daemon) Scan() error {
	result, err := d.parser.Scan(d.project.ScanDir)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	d.mu.Lock()
	d.lastScanResult = result

	diffResult := d.diffDetector.Diff(result.APIs)
	d.lastDiffResult = diffResult
	d.lastStats = diff.CalculateStats(diffResult.All)
	d.lastOpenAPI = d.openapiBuilder.Build(&model.ScanResult{
		APIs:     diffResult.All,
		Schemas:  result.Schemas,
		ScanTime: result.ScanTime,
	})

	d.updateMockServer()
	d.mu.Unlock()

	go d.diffDetector.CleanupExpired()

	return nil
}

func (d *Daemon) StartWatch() error {
	w, err := watch.New(d.project.ScanDir)
	if err != nil {
		return fmt.Errorf("create watcher failed: %w", err)
	}

	d.watch = w

	go func() {
		for dir := range w.Events() {
			fmt.Printf("[watch] file changed in %s, rescanning...\n", dir)
			if err := d.Scan(); err != nil {
				fmt.Printf("[watch] rescan failed: %v\n", err)
			} else {
				fmt.Printf("[watch] rescan completed successfully\n")
			}
		}
	}()

	return nil
}

func (d *Daemon) StartServer() error {
	port := getEnvInt("PORT", 8080)

	mux := http.NewServeMux()

	mux.HandleFunc("/", corsMiddleware(d.handleHTML))
	mux.HandleFunc("/openapi.json", corsMiddleware(d.handleOpenAPIJSON))
	mux.HandleFunc("/openapi.yaml", corsMiddleware(d.handleOpenAPIYAML))
	mux.HandleFunc("/postman.json", corsMiddleware(d.handlePostman))
	mux.HandleFunc("/docs.md", corsMiddleware(d.handleMarkdown))
	mux.HandleFunc("/api/scan", corsMiddleware(d.handleScan))
	mux.HandleFunc("/api/mock/start", corsMiddleware(d.handleMockStart))
	mux.HandleFunc("/api/mock/stop", corsMiddleware(d.handleMockStop))
	mux.HandleFunc("/api/stats", corsMiddleware(d.handleStats))

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Server starting on %s\n", addr)
	fmt.Printf("  HTML Docs:      http://localhost:%d/\n", port)
	fmt.Printf("  OpenAPI JSON:   http://localhost:%d/openapi.json\n", port)
	fmt.Printf("  OpenAPI YAML:   http://localhost:%d/openapi.yaml\n", port)
	fmt.Printf("  Postman:        http://localhost:%d/postman.json\n", port)
	fmt.Printf("  Markdown:       http://localhost:%d/docs.md\n", port)

	return http.ListenAndServe(addr, mux)
}

func (d *Daemon) Stop() error {
	if d.watch != nil {
		d.watch.Close()
	}
	if d.mockRunning && d.mockServer != nil {
		d.mockServer.Stop()
	}
	return nil
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

func (d *Daemon) handleHTML(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastOpenAPI == nil {
		http.Error(w, "No data available, run /api/scan first", http.StatusServiceUnavailable)
		return
	}

	html, err := renderer.ToHTML(d.lastOpenAPI, d.lastDiffResult, d.lastStats, d.mockPort)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func (d *Daemon) handleOpenAPIJSON(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastOpenAPI == nil {
		http.Error(w, "No data available", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(d.lastOpenAPI)
}

func (d *Daemon) handleOpenAPIYAML(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastOpenAPI == nil {
		http.Error(w, "No data available", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	yamlData, err := renderer.ToYAML(d.lastOpenAPI)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(yamlData)
}

func (d *Daemon) handlePostman(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastOpenAPI == nil {
		http.Error(w, "No data available", http.StatusServiceUnavailable)
		return
	}

	collection := renderer.ToPostmanCollection(d.lastOpenAPI)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(collection)
}

func (d *Daemon) handleMarkdown(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastOpenAPI == nil {
		http.Error(w, "No data available", http.StatusServiceUnavailable)
		return
	}

	md := renderer.ToMarkdown(d.lastOpenAPI, d.lastStats)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Write([]byte(md))
}

func (d *Daemon) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := d.Scan(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"apis":   d.lastStats.TotalAPIs,
	})
}

func (d *Daemon) handleMockStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.mockRunning {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "already_running",
			"port":   d.mockPort,
		})
		return
	}

	if d.lastScanResult == nil {
		http.Error(w, "No scan data available", http.StatusServiceUnavailable)
		return
	}

	d.mockServer = mock.NewMockServer(d.lastDiffResult.All, d.lastScanResult.Schemas)
	if err := d.mockServer.Start(d.mockPort); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	d.mockRunning = true

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "started",
		"port":   d.mockPort,
	})
}

func (d *Daemon) handleMockStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.mockRunning {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "not_running",
		})
		return
	}

	if d.mockServer != nil {
		d.mockServer.Stop()
	}

	d.mockRunning = false

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "stopped",
	})
}

func (d *Daemon) handleStats(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.lastStats == nil {
		http.Error(w, "No data available", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d.lastStats)
}

func (d *Daemon) updateMockServer() {
	if d.mockRunning && d.lastScanResult != nil {
		if d.mockServer != nil {
			d.mockServer.Stop()
		}
		d.mockServer = mock.NewMockServer(d.lastDiffResult.All, d.lastScanResult.Schemas)
		d.mockServer.Start(d.mockPort)
	}
}

func getEnvInt(key string, defaultValue int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultValue
}

func Run() error {
	project := &model.Project{
		Name:        os.Getenv("PROJECT_NAME"),
		Description: os.Getenv("PROJECT_DESC"),
		Version:     os.Getenv("PROJECT_VERSION"),
		BasePath:    os.Getenv("BASE_PATH"),
		ScanDir:     os.Getenv("SCAN_DIR"),
	}

	d, err := New(project)
	if err != nil {
		return err
	}

	if err := d.Scan(); err != nil {
		fmt.Printf("Initial scan failed: %v\n", err)
	} else {
		fmt.Printf("Initial scan completed: %d APIs found\n", d.lastStats.TotalAPIs)
	}

	watchMode := os.Getenv("WATCH") != "false"
	if watchMode {
		if err := d.StartWatch(); err != nil {
			fmt.Printf("Warning: watch mode disabled: %v\n", err)
		} else {
			fmt.Println("Watch mode enabled, monitoring file changes...")
		}
	}

	return d.StartServer()
}
