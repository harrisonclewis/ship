package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/harrisonclewis/ship/internal/ops"
)

const requiresAuthentication = "Requires authentication"

type sshUnlockDoneMsg struct {
	server string
	err    error
}

func (m *model) openSSHUnlock() {
	m.openingServer = ""
	if m.dryRun {
		m.openNotice("Unlock SSH key", "Run Ship without --dry-run to load the key into your SSH agent.")
		return
	}
	server := m.serverName
	srv, err := m.backend.Server(server)
	if err != nil {
		m.openNotice("Unlock SSH key", err.Error())
		return
	}
	cmd, err := ops.SSHUnlockCommand(srv)
	if err != nil {
		m.openNotice("Unlock SSH key", err.Error())
		return
	}
	m.openConfirm("Enter SSH key passphrase", "OpenSSH will ask for the passphrase in your terminal and load the key into your SSH agent.", func() tea.Cmd {
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			return sshUnlockDoneMsg{server: server, err: err}
		})
	})
	m.confirm.yesHint = "enter passphrase"
	m.confirm.noHint = "cancel"
}
