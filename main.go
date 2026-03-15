package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kayushkin/agent-dashboard/pkg/agents"
	"github.com/kayushkin/agent-dashboard/pkg/sessions"
	"github.com/kayushkin/agent-dashboard/pkg/tests"
)

var (
	agentManager   *agents.Manager
	sessionManager *sessions.Manager
	testManager    *tests.Manager
)

func main() {
	// Initialize managers
	agentManager = agents.NewManager()
	sessionManager = sessions.NewManager()
	testManager = tests.NewManager()

	// Configure agents to monitor
	homeDir, _ := os.UserHomeDir()
	agentConfigs := []agents.Config{
		{ID: "main", Name: "Claxon (Main)", RepoPath: filepath.Join(homeDir, ".openclaw/workspace")},
		{ID: "inber", Name: "Inber", RepoPath: filepath.Join(homeDir, "life/repos/inber")},
		{ID: "argraphments", Name: "Argraphments", RepoPath: filepath.Join(homeDir, "life/repos/argraphments")},
		{ID: "session-stream", Name: "Session Stream", RepoPath: filepath.Join(homeDir, "life/repos/session-stream")},
		{ID: "kayushkin", Name: "Kayushkin.com", RepoPath: filepath.Join(homeDir, "life/repos/kayushkin.com")},
		{ID: "downloadstack", Name: "Downloadstack", RepoPath: filepath.Join(homeDir, "life/repos/downloadstack")},
		{ID: "claxon-android", Name: "Claxon Android", RepoPath: filepath.Join(homeDir, "life/repos/claxon-android")},
		{ID: "modelstack", Name: "Modelstack", RepoPath: filepath.Join(homeDir, "life/repos/modelstack")},
	}

	for _, cfg := range agentConfigs {
		agentManager.AddAgent(cfg)
	}

	// Configure session log paths
	sessionManager.AddLogPath(filepath.Join(homeDir, ".openclaw/sessions"))
	sessionManager.AddLogPath(filepath.Join(homeDir, "life/repos/inber/logs"))

	// Initial scan
	log.Println("Scanning agents...")
	agentManager.ScanAll()
	log.Println("Loading sessions...")
	sessionManager.LoadAll()

	// Setup routes
	http.HandleFunc("/api/agents", handleAgents)
	http.HandleFunc("/api/agents/", handleAgentDetail)
	http.HandleFunc("/api/sessions", handleSessions)
	http.HandleFunc("/api/sessions/", handleSessionDetail)
	http.HandleFunc("/api/tests/", handleTests)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// Start background refresh
	go backgroundRefresh()

	log.Println("Starting server on :8090")
	log.Fatal(http.ListenAndServe(":8090", nil))
}

func backgroundRefresh() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		agentManager.ScanAll()
		sessionManager.LoadAll()
	}
}

func handleAgents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agentManager.GetAll())
}

func handleAgentDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/agents/")
	agent := agentManager.Get(id)
	if agent == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agent)
}

func handleSessions(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent")
	limit := 50
	
	sessions := sessionManager.GetRecent(agentID, limit)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func handleSessionDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	session := sessionManager.Get(id)
	if session == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func handleTests(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/tests/")
	parts := strings.Split(path, "/")
	agentID := parts[0]
	
	agent := agentManager.Get(agentID)
	if agent == nil {
		http.NotFound(w, r)
		return
	}

	if r.Method == "POST" && len(parts) > 1 && parts[1] == "run" {
		// Trigger test run
		go func() {
			result := testManager.RunTests(agent.RepoPath)
			agent.TestResult = result
		}()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "running"})
		return
	}

	// Return cached test results
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agent.TestResult)
}
