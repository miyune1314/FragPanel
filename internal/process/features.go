package process

// Logs returns a snapshot copy of the instance's buffered log lines.
func (m *Manager) Logs(id string) ([]LogLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return nil, ErrNotFound
	}
	return append([]LogLine(nil), rt.logs...), nil
}
