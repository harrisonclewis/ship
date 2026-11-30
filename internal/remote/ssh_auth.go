package remote

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
)

// ErrSSHAuthentication identifies an OpenSSH public-key authentication failure.
var ErrSSHAuthentication = errors.New("SSH authentication required")

func runBatchSSH(cmd *exec.Cmd) error {
	var diagnostic sshDiagnostic
	if cmd.Stderr == nil {
		cmd.Stderr = &diagnostic
	} else {
		cmd.Stderr = io.MultiWriter(cmd.Stderr, &diagnostic)
	}

	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 255 && isSSHAuthenticationFailure(diagnostic.buf.String()) {
		return fmt.Errorf("%w: %w", ErrSSHAuthentication, err)
	}
	return err
}

// Bound retained stderr while continuing to stream every byte to the caller.
type sshDiagnostic struct{ buf bytes.Buffer }

func (d *sshDiagnostic) Write(p []byte) (int, error) {
	const maxDiagnostic = 8 << 10
	_, _ = d.buf.Write(p[:min(len(p), maxDiagnostic-d.buf.Len())])
	return len(p), nil
}

func isSSHAuthenticationFailure(stderr string) bool {
	for line := range strings.SplitSeq(stderr, "\n") {
		_, methods, found := strings.Cut(strings.TrimSpace(line), ": Permission denied (")
		if methods, complete := strings.CutSuffix(methods, ")."); found && complete && slices.Contains(strings.Split(methods, ","), "publickey") {
			return true
		}
	}
	return false
}
