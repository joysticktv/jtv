package auth

import (
	"os/exec"
	"runtime"
)

// openBrowser best-effort opens a URL in the user's default browser. If it
// fails, the caller has already printed the URL for manual copy-paste.
func openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "windows":
		cmd, args = "rundll32", []string{"url.dll,FileProtocolHandler"}
	default: // linux, bsd, ...
		cmd = "xdg-open"
	}
	_ = exec.Command(cmd, append(args, url)...).Start()
}
