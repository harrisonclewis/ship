package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/harrisonclewis/ship/internal/remote"
)

func TestSSHUnlockDialogWorksWithoutRemoteStatus(t *testing.T) {
	if _, err := exec.LookPath("ssh-add"); err != nil {
		t.Skip("OpenSSH ssh-add is unavailable")
	}
	identity := filepath.Join(t.TempDir(), "test-key")
	if err := os.WriteFile(identity, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m, _ := testModel(t, "servers:\n  prod:\n    host: ops@example.com\n    identity_file: '"+filepath.ToSlash(identity)+"'\n")
	m.page = pageServer
	m.serverName = "prod"

	m, cmd := press(t, m, "K")
	if cmd != nil || m.confirm == nil || m.confirm.title != "Enter SSH key passphrase" {
		t.Fatal("unlock should open a dialog before running ssh-add")
	}
	m, cmd = press(t, m, "esc")
	if cmd != nil || m.confirm != nil {
		t.Fatal("cancel should close the dialog without running ssh-add")
	}
	m, _ = press(t, m, "K")
	m, cmd = press(t, m, "enter")
	if cmd == nil || m.confirm != nil {
		t.Fatal("confirmation should hand off to the OpenSSH prompt")
	}
}

func TestSelectingServerRequiringAuthentication(t *testing.T) {
	if _, err := exec.LookPath("ssh-add"); err != nil {
		t.Skip("OpenSSH ssh-add is unavailable")
	}
	identity := filepath.Join(t.TempDir(), "test-key")
	if err := os.WriteFile(identity, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	doc := "servers:\n  prod:\n    host: ops@example.com\n    identity_file: '" + filepath.ToSlash(identity) + "'\n"
	auth := statusMsg{server: "prod", err: fmt.Errorf("check ship-agent: %w", remote.ErrSSHAuthentication)}
	for _, input := range []tea.Msg{
		keyMsg("enter"),
		tea.MouseMsg{X: 10, Y: 4, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft},
	} {
		m, _ := testModel(t, doc)
		m.Update(auth)
		if !strings.Contains(m.View(), "Requires authentication") || m.confirm != nil {
			t.Fatal("server list should flag authentication without opening a dialog yet")
		}
		_, cmd := m.Update(input)
		if cmd != nil || m.page != pageServer || m.confirm == nil || m.confirm.title != "Enter SSH key passphrase" {
			t.Fatalf("selecting the locked row did not open the passphrase dialog, input %v", input)
		}
	}

	m, _ := testModel(t, doc)
	m, _ = press(t, m, "enter")
	m.Update(auth)
	if m.confirm == nil || m.confirm.title != "Enter SSH key passphrase" {
		t.Fatal("selecting the row before the probe finished should still open the passphrase dialog")
	}

	m, _ = testModel(t, doc)
	m.Update(statusMsg{server: "prod", err: errors.New("Host key verification failed")})
	m, _ = press(t, m, "enter")
	if m.confirm != nil {
		t.Fatal("host-key failures should not open the passphrase dialog")
	}
}
