package remote

import "testing"

func TestSSHAuthenticationFailure(t *testing.T) {
	for _, tc := range []struct {
		stderr string
		want   bool
	}{
		{"ops@example.com: Permission denied (publickey).\r\n", true},
		{"Warning: using alternate identity\nops@example.com: Permission denied (keyboard-interactive,publickey).\n", true},
		{"ops@example.com: Permission denied (password).\n", false},
		{"Host key verification failed.\n", false},
		{"ssh: connect to host example.com port 22: Connection timed out\n", false},
		{"sudo: a password is required\n", false},
	} {
		if got := isSSHAuthenticationFailure(tc.stderr); got != tc.want {
			t.Errorf("isSSHAuthenticationFailure(%q) = %v, want %v", tc.stderr, got, tc.want)
		}
	}
}
