package site

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A checkout writes every file at once, so filesystem times on a build server
// say when it was cloned, not when a page changed. Git knows the latter.
type pageDates struct {
	root      string
	committed map[string]time.Time
}

// of returns when a source file was last committed. It is zero for a file that
// Git cannot date: untracked, ignored or modified since its last commit.
func (d pageDates) of(sourcePath string) time.Time {
	relative, err := filepath.Rel(d.root, sourcePath)
	if err != nil {
		return time.Time{}
	}
	return d.committed[filepath.ToSlash(relative)]
}

// gitDates reads the history of every file under contentDir with one walk of
// the log. Outside a repository, without Git or in a shallow clone it returns
// nothing, which leaves pages with their filesystem times.
func gitDates(contentDir string) pageDates {
	dates := pageDates{root: contentDir, committed: map[string]time.Time{}}
	shallow, err := gitOutput(contentDir, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return dates
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		// Every file would be dated by the newest commit that was fetched.
		fmt.Fprintln(os.Stderr, "Notice: shallow Git clone, so page dates come from the filesystem. Fetch the full history (git fetch --unshallow) to date pages from commits.")
		return dates
	}
	// Names are read from the top of the repository: combined merge diffs
	// ignore --relative.
	prefix, err := gitOutput(contentDir, "rev-parse", "--show-prefix")
	if err != nil {
		return dates
	}
	directory := strings.TrimSuffix(string(prefix), "\n")
	// A merge counts for a file only when it differs from every parent, as
	// when a conflict was resolved by hand.
	history, err := gitOutput(contentDir, "log", "-z", "--no-renames", "--name-only", "--diff-merges=dense-combined", "--format=%x01%ct", "--", ".")
	if err != nil {
		return dates
	}
	var commit time.Time
	for field := range bytes.SplitSeq(history, []byte{0}) {
		name := strings.TrimPrefix(string(field), "\n")
		if seconds, ok := strings.CutPrefix(name, "\x01"); ok {
			// A commit without changes here is followed directly by the next.
			seconds, _, _ = strings.Cut(seconds, "\n")
			value, err := strconv.ParseInt(seconds, 10, 64)
			if err != nil {
				return pageDates{root: contentDir}
			}
			commit = time.Unix(value, 0).UTC()
		} else if relative, ok := strings.CutPrefix(name, directory); ok && relative != "" && commit.After(dates.committed[relative]) {
			dates.committed[relative] = commit
		}
	}
	changed, err := gitOutput(contentDir, "diff", "-z", "--no-renames", "--relative", "--name-only", "--no-ext-diff", "--no-textconv", "HEAD", "--", ".")
	if err != nil {
		return pageDates{root: contentDir}
	}
	for field := range bytes.SplitSeq(changed, []byte{0}) {
		delete(dates.committed, string(field))
	}
	return dates
}

// gitOutput runs a read-only Git command. A repository's own configuration
// must not be able to start a program during a documentation build.
func gitOutput(directory string, args ...string) ([]byte, error) {
	command := exec.Command("git", append([]string{"-C", directory, "-c", "core.fsmonitor=false", "-c", "log.showSignature=false"}, args...)...)
	return command.Output()
}
