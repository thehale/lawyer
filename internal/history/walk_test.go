// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package history

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	_ "github.com/thehale/lawyer/internal/languages"
	"github.com/thehale/lawyer/internal/paths"
)

func TestWalkFollowsRenames(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("one")})
	move(t, "2021", "a.sh", "b.sh")
	commit(t, "2022", map[string]string{"b.sh": body("two")})
	move(t, "2023", "b.sh", "a.sh")

	if got := walkedYears("a.sh"); got != "a.sh 2020-2022" {
		t.Errorf("years %q", got)
	}
}

func TestWalkSkipsHeaderOnlyCommits(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": "echo\n"})
	commit(t, "2021", map[string]string{"a.sh": "# Copyright (c) 2020 Joseph Hale\n# SPDX-License-Identifier: MPL-2.0\n\necho\n"})

	if got := walkedYears("a.sh"); got != "a.sh 2020" {
		t.Errorf("years %q", got)
	}
}

func TestWalkCountsEveryBranchAndMergeResolution(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("base")})
	branch(t, "2022", map[string]string{"a.sh": body("side")})
	commit(t, "2021", map[string]string{"a.sh": body("main")})
	merge(t, "2023")
	commit(t, "2024", map[string]string{"a.sh": body("resolved")})

	if got := walkedYears("a.sh"); got != "a.sh 2020-2024" {
		t.Errorf("years %q", got)
	}
}

func TestWalkCountsASideEditTheMergeDiscarded(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("base")})
	branch(t, "2022", map[string]string{"a.sh": body("side")})
	merge(t, "2023", "--strategy=ours")

	if got := walkedYears("a.sh"); got != "a.sh 2020-2022" {
		t.Errorf("years %q", got)
	}
}

func TestWalkStartsACopyAtTheCopy(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("one")})
	commit(t, "2021", map[string]string{"b.sh": body("one") + "echo copied\n"})

	if got := walkedYears("a.sh", "b.sh"); got != "a.sh 2020, b.sh 2021" {
		t.Errorf("years %q", got)
	}
}

func TestWalkMissesABranchEditToTheNameARenameLeft(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"old.sh": body("one")})
	branch(t, "2022", map[string]string{"old.sh": body("two")})
	move(t, "2021", "old.sh", "new.sh")
	merge(t, "2023")

	if got := walkedYears("new.sh"); got != "new.sh 2020" {
		t.Errorf("years %q", got)
	}
}

func TestWalkFollowsAModuleMovedAndRenamedInOneCommit(t *testing.T) {
	createRepository(t)
	_ = os.Mkdir("module", 0o755)
	files := map[string]string{}
	for index := range 1001 {
		files[fmt.Sprintf("module/%d.sh", index)] = body(strconv.Itoa(index))
	}
	commit(t, "2020", files)
	_ = os.RemoveAll("module")
	_ = os.Mkdir("package", 0o755)
	moved := map[string]string{}
	for index := range 1001 {
		moved[fmt.Sprintf("package/renamed-%d.sh", index)] = body(strconv.Itoa(index)) + "echo moved\n"
	}
	commit(t, "2021", moved)

	if got := walkedYears("package/renamed-7.sh"); got != "package/renamed-7.sh 2020-2021" {
		t.Errorf("years %q", got)
	}
}

func TestWalkDatesTheRootCommitWhateverTheConfiguration(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("one")})
	configure(t, "log.showRoot", "false")

	if got := walkedYears("a.sh"); got != "a.sh 2020" {
		t.Errorf("years %q", got)
	}
}

func TestWalkFollowsARenameIntoACommitDatedBeforeIt(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("one")})
	move(t, "2022", "a.sh", "b.sh")
	branch(t, "2018", map[string]string{"b.sh": body("two")})
	commit(t, "2024", map[string]string{"c.sh": body("three")})
	merge(t, "2025")

	if got := walkedYears("b.sh"); got != "b.sh 2018-2020" {
		t.Errorf("years %q", got)
	}
}

func TestWalkTakesNullBytesInADiffAsText(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{".gitattributes": "*.sh binary\n", "a.sh": body("one") + "\x00 two\n"})
	commit(t, "2022", map[string]string{"a.sh": body("one") + "\x00 three\n"})

	if got := walkedYears("a.sh"); got != "a.sh 2020-2022" {
		t.Errorf("years %q", got)
	}
}

func TestWalkNamesFilesFromASubdirectory(t *testing.T) {
	createRepository(t)
	_ = os.Mkdir("sub", 0o755)
	commit(t, "2020", map[string]string{"sub/a b.sh": body("one"), "sub/\"odd\".sh": body("one")})
	move(t, "2021", "sub/a b.sh", "sub/c d.sh")
	t.Chdir("sub")

	if got := walkedYears("c d.sh", `"odd".sh`); got != `c d.sh 2020, "odd".sh 2020` {
		t.Errorf("years %q", got)
	}
}

func TestWalkLeavesEditsUndatedWhenGitFails(t *testing.T) {
	createRepository(t)
	commit(t, "2020", map[string]string{"a.sh": body("one")})
	commit(t, "2022", map[string]string{"a.sh": body("two")})
	removeObject(t, "HEAD~:a.sh")

	history, err := Of(".").Walk([]paths.Path{"a.sh"})
	if err == nil || history.IsEveryEditDated() {
		t.Errorf("error %v, every edit dated %v", err, history.IsEveryEditDated())
	}
}

func removeObject(t *testing.T, revision string) {
	name, err := exec.Command("git", "rev-parse", revision).Output()
	if err != nil {
		t.Fatal(err)
	}
	object := strings.TrimSpace(string(name))
	if err := os.Remove(filepath.Join(".git", "objects", object[:2], object[2:])); err != nil {
		t.Fatal(err)
	}
}

func configure(t *testing.T, key, value string) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", key)
	t.Setenv("GIT_CONFIG_VALUE_0", value)
}

func walkedYears(files ...paths.Path) string {
	history := Of(".")
	edits, _ := history.committedYearsOf(history.namesOf(files))
	var years []string
	for _, file := range files {
		years = append(years, string(file)+" "+rangeOf(edits[file]).String())
	}
	return strings.Join(years, ", ")
}

func body(text string) string {
	return "# Copyright (c) 2020 Joseph Hale\n# SPDX-License-Identifier: MPL-2.0\n\n" + strings.Repeat("echo the same long line\n", 20) + "echo " + text + "\n"
}

func createRepository(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(directory))
	runGit(t, "", "init", "--quiet")
}

func commit(t *testing.T, year string, files map[string]string) {
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, year+"-06-01T12:00:00Z", "add", "--all")
	runGit(t, year+"-06-01T12:00:00Z", "commit", "--quiet", "--message", year)
}

func removeAll(t *testing.T, files ...string) {
	for _, file := range files {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
}

func move(t *testing.T, year, from, to string) {
	if err := os.Rename(from, to); err != nil {
		t.Fatal(err)
	}
	commit(t, year, nil)
}

func branch(t *testing.T, year string, files map[string]string) {
	runGit(t, "", "checkout", "--quiet", "-b", "side")
	commit(t, year, files)
	runGit(t, "", "checkout", "--quiet", "-")
}

func merge(t *testing.T, year string, options ...string) {
	date := year + "-06-01T12:00:00Z"
	command := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "merge", "--quiet", "--no-edit"}, append(options, "side")...)...)
	command.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	_ = command.Run()
	runGit(t, date, "commit", "--quiet", "--all", "--allow-empty", "--message", "merge")
}

func runGit(t *testing.T, date string, args ...string) {
	command := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	command.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	if printed, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, printed)
	}
}
