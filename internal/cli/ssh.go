package cli

import (
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"

	"github.com/harrisonclewis/ship/internal/config"
	"github.com/harrisonclewis/ship/internal/ops"
	"github.com/harrisonclewis/ship/internal/remote"
)

func cmdSSH(o *options, cfg *config.Config, server string, args []string) error {
	if len(args) != 1 || args[0] != "unlock" {
		return usageErr("usage: ship <server> ssh unlock")
	}
	srv, err := cfg.Server(server)
	if err != nil {
		return err
	}
	cmd, err := ops.SSHUnlockCommand(srv)
	if err != nil {
		return err
	}
	if o.dryRun {
		fmt.Fprintln(o.out, "$ "+remote.ShellJoin(cmd.Args))
		return nil
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		return fmt.Errorf("ssh unlock needs an interactive terminal")
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = o.in, o.out, o.errOut
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("load SSH key for %s: %w", server, err)
	}
	return nil
}
