// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package git

import (
	"bufio"
	"iter"
	"os"
	"os/exec"
	"strings"
)

// Run runs git in dir, taking every pathspec literally, and returns what it
// printed.
func Run(dir string, args ...string) (string, error) {
	stdout, err := command(dir, args...).Output()
	return string(stdout), err
}

func Lines(dir string, args ...string) iter.Seq[string] {
	return func(yield func(string) bool) {
		git := command(dir, args...)
		stdout, err := git.StdoutPipe()
		if err == nil && git.Start() == nil {
			lines := bufio.NewReader(stdout)
			for proceed := true; proceed; {
				line, err := lines.ReadString('\n')
				proceed = err == nil && yield(strings.TrimSuffix(line, "\n"))
			}
			_ = git.Process.Kill()
			_ = git.Wait()
		}
	}
}

func command(dir string, args ...string) *exec.Cmd {
	git := exec.Command("git", append([]string{"-C", dir}, args...)...)
	git.Env = append(os.Environ(), "GIT_LITERAL_PATHSPECS=1")
	return git
}

// IsInCheckout reports whether dir is inside a git checkout.
func IsInCheckout(dir string) bool {
	output, err := Run(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(output) == "true"
}
