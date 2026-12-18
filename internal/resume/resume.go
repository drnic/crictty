// Package resume asks the terminal to run crictty again after the terminal
// restarts, with the Program Resume Protocol (OSC 7577).
// Spec: https://www.superlogical.com/rex/docs/build/program-resume
package resume

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const tokenEnv = "OSC7577_TOKEN"

// Reporter sends resume reports for this process. It does nothing when the
// terminal does not support the protocol.
type Reporter struct {
	token string
}

// New takes the token from the environment and removes it, so that child
// processes never see it
func New() Reporter {
	token := os.Getenv(tokenEnv)
	os.Unsetenv(tokenEnv)
	return Reporter{token: token}
}

// Report tells the terminal to resume this process with its own command line
func (r Reporter) Report() {
	argv, err := command(os.Args)
	if err != nil {
		return
	}
	r.send("argv=" + encode(argv))
}

// Clear tells the terminal not to resume this process. Call it only when the
// user quits, not when the terminal ends the process.
func (r Reporter) Clear() {
	r.send("clear=1")
}

func (r Reporter) send(action string) {
	if r.token == "" {
		return
	}
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer tty.Close()
	fmt.Fprint(tty, sequence(os.Getpid(), time.Now().Unix(), action, r.token))
}

// command makes a relative program path absolute, because the protocol accepts
// only a bare name or an absolute path
func command(args []string) ([]string, error) {
	program := args[0]
	if filepath.Base(program) != program {
		abs, err := filepath.Abs(program)
		if err != nil {
			return nil, err
		}
		program = abs
	}
	return append([]string{program}, args[1:]...), nil
}

func encode(argv []string) string {
	encoded := make([]string, len(argv))
	for i, arg := range argv {
		encoded[i] = base64.StdEncoding.EncodeToString([]byte(arg))
	}
	return strings.Join(encoded, ",")
}

func sequence(pid int, now int64, action, token string) string {
	body := fmt.Sprintf("pid=%d:time=%d:%s", pid, now, action)
	mac := sha256.Sum256([]byte(body + ":" + token))
	return fmt.Sprintf("\x1b]7577;%s:mac=%x\x1b\\", body, mac)
}
