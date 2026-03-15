package agents

import (
	"os/exec"
	"strings"
	"sync"
)

type Config struct {
	ID       string
	Name     string
	RepoPath string
}

type TestResult struct {
	Status string `json:"status"`
	Output string `json:"output"`
}

type Agent struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	RepoPath   string      `json:"repo_path"`
	Status     string      `json:"status"`
	LastCommit string      `json:"last_commit"`
	TestStatus string      `json:"test_status"`
	TestResult *TestResult `json:"test_result,omitempty"`
}

type Manager struct {
	mu     sync.RWMutex
	agents map[string]*Agent
	order  []string
}

func NewManager() *Manager {
	return &Manager{agents: make(map[string]*Agent)}
}

func (m *Manager) AddAgent(cfg Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.agents[cfg.ID] = &Agent{ID: cfg.ID, Name: cfg.Name, RepoPath: cfg.RepoPath, Status: "idle"}
	m.order = append(m.order, cfg.ID)
}

func (m *Manager) Get(id string) *Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.agents[id]
}

func (m *Manager) GetAll() []*Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*Agent, 0, len(m.order))
	for _, id := range m.order {
		result = append(result, m.agents[id])
	}
	return result
}

func (m *Manager) ScanAll() {
	m.mu.RLock()
	ids := make([]string, len(m.order))
	copy(ids, m.order)
	m.mu.RUnlock()

	for _, id := range ids {
		m.mu.RLock()
		a := m.agents[id]
		m.mu.RUnlock()
		if a == nil {
			continue
		}
		commit := getLastCommit(a.RepoPath)
		m.mu.Lock()
		a.LastCommit = commit
		m.mu.Unlock()
	}
}

func getLastCommit(repoPath string) string {
	cmd := exec.Command("git", "-C", repoPath, "log", "-1", "--format=%H %s")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
