package resume

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The expected sequences are the examples in the protocol specification
func TestSequence(t *testing.T) {
	const token = "dummy-token-replace-me"
	nvim := []string{"nvim", "-S", "/home/user/.local/state/nvim/sessions/8f2c1d.vim"}

	tests := map[string]struct{ action, want string }{
		"argv": {
			"argv=" + encode(nvim),
			"\x1b]7577;pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt:mac=9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b\x1b\\",
		},
		"clear": {
			"clear=1",
			"\x1b]7577;pid=74877:time=1795543200:clear=1:mac=c30603369f98fef581a4098be889175b0c74f0641e49f8b25f4326cb38f97c93\x1b\\",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := sequence(74877, 1795543200, tt.action, token); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCommand(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(wd, "crictty")

	tests := []struct{ args, want []string }{
		{[]string{"crictty", "-m", "118928"}, []string{"crictty", "-m", "118928"}},
		{[]string{"./crictty", "-t", "30000"}, []string{abs, "-t", "30000"}},
		{[]string{abs}, []string{abs}},
	}
	for _, tt := range tests {
		got, err := command(tt.args)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("command(%q) = %q, want %q", tt.args, got, tt.want)
		}
	}
}

func TestNewRemovesToken(t *testing.T) {
	t.Setenv(tokenEnv, "secret")
	if r := New(); r.token != "secret" {
		t.Errorf("token = %q, want %q", r.token, "secret")
	}
	if _, ok := os.LookupEnv(tokenEnv); ok {
		t.Error("the token is still in the environment")
	}
}
