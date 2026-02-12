package agent

import (
	"sync"

	"github.com/maestro-org/maestro/pkg/types"
)

type Memory struct {
	messages []types.Message
	mu       sync.RWMutex
	maxSize  int
}

func NewMemory() *Memory {
	return &Memory{
		messages: make([]types.Message, 0),
		maxSize:  100, // default
	}
}

func (m *Memory) Add(msg types.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, msg)
	if len(m.messages) > m.maxSize {
		m.messages = m.messages[1:]
	}
}

func (m *Memory) Get() []types.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	copy := make([]types.Message, len(m.messages))
	for i, msg := range m.messages {
		copy[i] = msg
	}
	return copy
}

func (m *Memory) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = make([]types.Message, 0)
}
