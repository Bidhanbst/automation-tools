package git

import (
	"os"
	"os/exec"
)

func Clone(repo, branch, dir string) error {

	_ = os.RemoveAll(dir)
	cmd := exec.Command("git", "clone", "-b", branch, repo, dir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
