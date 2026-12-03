package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const version = "v1.0.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println("gh-as", version)
		fmt.Println("Usage: gh-as <github-login> <gh-command> [arguments]")
		return 0
	}
	if len(args) < 2 || strings.TrimSpace(args[0]) == "" {
		fmt.Fprintln(os.Stderr, "Usage: gh-as <github-login> <gh-command> [arguments]")
		return 2
	}

	gh, err := exec.LookPath("gh")
	if err != nil {
		fmt.Fprintln(os.Stderr, "gh-as: GitHub CLI (gh) was not found on PATH.")
		return 1
	}

	login := args[0]
	auth := exec.Command(gh, "auth", "token", "--hostname", "github.com", "--user="+login)
	auth.Stderr = os.Stderr
	output, err := auth.Output()
	token := strings.TrimSpace(string(output))
	if err != nil || token == "" {
		fmt.Fprintf(os.Stderr, "gh-as: could not retrieve the GitHub token for %q.\n", login)
		return 1
	}

	command := exec.Command(gh, args[1:]...)
	command.Env = append(os.Environ(), "GH_TOKEN="+token)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && exitError.ExitCode() >= 0 {
			return exitError.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "gh-as: %v\n", err)
		return 1
	}

	return 0
}
