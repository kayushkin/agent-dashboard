package sessions

import "sync"

type Session struct {
	ID      string `json:"id"`
	AgentID string `json:"agent_id"`
	Status  string `json:"status"`
}

type Manager struct {
	mu       sync.RWMutex
	logPaths []string
	sessions []*Session
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) AddLogPath(p string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logPaths = append(m.logPaths, p)
}

func (m *Manager) LoadAll() {
	// TODO: scan log paths for session files
}

func (m *Manager) GetRecent(agentID string, limit int) []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*Session
	for _, s := range m.sessions {
		if agentID != "" && s.AgentID != agentID {
			continue
		}
		result = append(result, s)
		if len(result) >= limit {
			break
		}
	}
	return result
}

func (m *Manager) Get(id string) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s.ID == id {
			return s
		}
	}
	return nil
}
