package cli

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSSHUnlockDryRunAndRequiresTerminal(t *testing.T) {
	if _, err := exec.LookPath("ssh-add"); err != nil {
		t.Skip("OpenSSH ssh-add is unavailable")
	}
	identity := filepath.Join(t.TempDir(), "test identity")
	if err := os.WriteFile(identity, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _ := writeConfig(t, "servers:\n  prod:\n    host: ops@example.com\n    identity_file: '"+filepath.ToSlash(identity)+"'\n")
	var out bytes.Buffer
	o := &options{dryRun: true, out: &out, errOut: io.Discard}
	if err := dispatchCommand(o, cfg, "prod", []string{"ssh", "unlock"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "'ssh-add' '--'") || !strings.Contains(out.String(), "test identity") {
		t.Fatalf("dry-run output = %q", out.String())
	}

	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	previous := os.Stdin
	os.Stdin = null
	defer func() { os.Stdin = previous }()

	o.dryRun = false
	o.yes = true
	if err := dispatchCommand(o, cfg, "prod", []string{"ssh", "unlock"}); err == nil || !strings.Contains(err.Error(), "interactive terminal") {
		t.Fatalf("unlock without a terminal returned %v", err)
	}
}
