// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package git

import (
	"bufio"
	"io"
	"iter"
	"math"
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

// Lines runs git as Run does and yields each line it prints, as it prints
// it, followed by an error if git failed.
func Lines(dir string, args ...string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		git := command(dir, args...)
		stdout, err := git.StdoutPipe()
		if err == nil {
			err = git.Start()
		}
		if err == nil {
			err = scan(git, stdout, yield)
		}
		if err != nil {
			yield("", err)
		}
	}
}

func scan(git *exec.Cmd, stdout io.Reader, yield func(string, error) bool) error {
	defer stop(git)
	lines := bufio.NewScanner(stdout)
	lines.Buffer(nil, math.MaxInt)
	isWanted := true
	for isWanted && lines.Scan() {
		isWanted = yield(lines.Text(), nil)
	}

	switch {
	case !isWanted:
		return nil
	case lines.Err() != nil:
		return lines.Err()
	default:
		return git.Wait()
	}
}

func stop(git *exec.Cmd) {
	_ = git.Process.Kill()
	_ = git.Wait()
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
