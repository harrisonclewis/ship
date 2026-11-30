package ops

import (
	"fmt"
	"os/exec"

	"github.com/harrisonclewis/ship/internal/config"
	"github.com/harrisonclewis/ship/internal/remote"
)

// SSHUnlockCommand delegates passphrase entry and key storage to OpenSSH.
func SSHUnlockCommand(server *config.Server) (*exec.Cmd, error) {
	if server.IsLocal() {
		return nil, fmt.Errorf("server %s uses a local connection", server.Name)
	}
	if server.IdentityFile == "" {
		return nil, fmt.Errorf("set identity_file for %s to unlock its key from Ship", server.Name)
	}
	if err := remote.CheckIdentityFile(server.IdentityFile); err != nil {
		return nil, err
	}
	cmd := exec.Command("ssh-add", "--", server.IdentityFile)
	if cmd.Err != nil {
		return nil, cmd.Err
	}
	cmd.Env = append(cmd.Environ(), "SSH_ASKPASS_REQUIRE=never")
	return cmd, nil
}
