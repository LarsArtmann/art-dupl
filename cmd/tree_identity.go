package cmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const treeIdentityTimeout = 5 * time.Second

type treeIdentity struct {
	rev   string
	dirty bool
}

func (t treeIdentity) String() string {
	if t.rev == "" {
		return ""
	}

	if t.dirty {
		return t.rev + " dirty"
	}

	return t.rev
}

var lookupTreeIdentity = scanTreeIdentity

func crawlRoot(paths []string) string {
	if len(paths) > 0 {
		return paths[0]
	}

	return "."
}

func treeLabel(ctx context.Context, paths []string) string {
	return lookupTreeIdentity(ctx, crawlRoot(paths)).String()
}

func scanTreeIdentity(ctx context.Context, root string) treeIdentity {
	dir := root
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		dir = filepath.Dir(root)
	}

	rev, ok := gitOutput(ctx, dir, "rev-parse", "--short", "HEAD")
	if !ok || rev == "" {
		return treeIdentity{}
	}

	status, ok := gitOutput(ctx, dir, "status", "--porcelain")
	if !ok {
		return treeIdentity{}
	}

	return treeIdentity{rev: rev, dirty: status != ""}
}

func gitOutput(ctx context.Context, dir string, args ...string) (string, bool) {
	gitCtx, cancel := context.WithTimeout(ctx, treeIdentityTimeout)
	defer cancel()

	out, err := exec.CommandContext(gitCtx, "git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return "", false
	}

	return strings.TrimSpace(string(out)), true
}
