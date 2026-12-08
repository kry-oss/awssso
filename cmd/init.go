package cmd

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Print shell integration code (add `eval \"$(awssso init)\"` to your .zshrc/.bashrc)",
	RunE:  runInit,
}

var shellFlag string

func init() {
	initCmd.Flags().StringVar(&shellFlag, "shell", "", "Shell type: bash or zsh (auto-detected if omitted)")
}

func runInit(_ *cobra.Command, _ []string) error {
	bin, err := os.Executable()
	if err != nil {
		bin = "awssso"
	}

	shell := shellFlag
	if shell == "" {
		shell = detectShell()
	}

	switch shell {
	case "fish":
		fmt.Printf(fishInit, bin, bin)
	default:
		fmt.Printf(bashInit, bin, bin)
	}
	return nil
}

func detectShell() string {
	shell := getEnv("SHELL")
	switch {
	case hasSuffix(shell, "fish"):
		return "fish"
	case hasSuffix(shell, "zsh"):
		return "zsh"
	case hasSuffix(shell, "bash"):
		return "bash"
	}
	// $SHELL unset or /bin/sh — fall back to more reliable detection.
	// On macOS, zsh has been the default shell since Catalina (2019).
	if runtime.GOOS == "darwin" {
		return "zsh"
	}
	// On Linux, try /etc/passwd for the user's login shell.
	if s := loginShellFromPasswd(); s != "" {
		return s
	}
	return "bash"
}

func loginShellFromPasswd() string {
	username := getEnv("USER")
	if username == "" {
		return ""
	}
	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, username+":") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) >= 7 {
			s := fields[6]
			switch {
			case hasSuffix(s, "fish"):
				return "fish"
			case hasSuffix(s, "zsh"):
				return "zsh"
			case hasSuffix(s, "bash"):
				return "bash"
			}
		}
	}
	return ""
}

const bashInit = `
# awssso shell integration
awssso() {
  local cmd="$1"
  local out
  if [[ -z "$cmd" || "$cmd" == "logout" ]]; then
    out=$(%s "$@" </dev/tty 2>/dev/tty) || return $?
    eval "$out"
  else
    %s "$@"
  fi
}
`

const fishInit = `
# awssso shell integration
function awssso
  set cmd $argv[1]
  if test -z "$cmd" -o "$cmd" = "logout"
    set out (command %s $argv </dev/tty 2>/dev/tty) || return $status
    eval $out
  else
    %s $argv
  end
end
`
