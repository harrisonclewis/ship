package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *model) visibleServerRows() int {
	return max(1, m.bodyHeight()-4)
}

func (m *model) openClickedServer(msg tea.MouseMsg) tea.Cmd {
	if m.page != pageServers || m.form != nil || m.confirm != nil ||
		msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft ||
		msg.X <= 0 || msg.X >= m.width-1 {
		return nil
	}
	// A header, tab bar, panel border and table heading precede the first row.
	firstRow := 4
	if m.toast != nil {
		firstRow += lipgloss.Height(renderToast(m.toast, m.width))
	}
	row := msg.Y - firstRow
	visible := m.visibleServerRows()
	names := m.backend.Servers()
	index := windowStart(m.serverCursor, len(names), visible) + row
	if row < 0 || row >= visible || index >= len(names) {
		return nil
	}
	m.serverCursor = index
	return m.openServer(names[index])
}
