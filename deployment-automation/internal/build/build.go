package build

import (
	"os"
	"os/exec"
)

func Build(dir string) error {
	cmd := exec.Command("go", "build", "-o", "app")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
