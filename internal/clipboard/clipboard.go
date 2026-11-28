package clipboard

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// CopyToClipboard writes text to the system clipboard using the platform tool.
func CopyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("clip")
	case "darwin":
		cmd = exec.Command("pbcopy")
	default:
		for _, tool := range []struct {
			name string
			args []string
		}{
			{"wl-copy", nil},
			{"xclip", []string{"-selection", "clipboard"}},
			{"xsel", []string{"--clipboard", "--input"}},
		} {
			if _, err := exec.LookPath(tool.name); err == nil {
				cmd = exec.Command(tool.name, tool.args...)
				break
			}
		}
		if cmd == nil {
			return errors.New("no clipboard tool found (install wl-copy, xclip, or xsel)")
		}
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
