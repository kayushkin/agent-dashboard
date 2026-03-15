package tests

import (
	"os/exec"
	"strings"

	"github.com/kayushkin/agent-dashboard/pkg/agents"
)

type Manager struct{}

func NewManager() *Manager { return &Manager{} }

func (m *Manager) RunTests(repoPath string) *agents.TestResult {
	// Try go test first
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = repoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &agents.TestResult{Status: "fail", Output: strings.TrimSpace(string(out))}
	}
	return &agents.TestResult{Status: "pass", Output: strings.TrimSpace(string(out))}
}
