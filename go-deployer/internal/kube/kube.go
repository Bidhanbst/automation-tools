package kube

import (
	"os"
	"os/exec"
)

func Deploy(namespace, deployment, image string) error {
	cmd := exec.Command("kubectl", "-n", namespace,
		"set", "image", "deployment/"+deployment,
		"*="+image)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func Wait(namespace, deployment string) error {
	cmd := exec.Command("kubectl", "-n", namespace,
		"rollout", "status", "deployment/"+deployment)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func Rollback(namespace, deployment string) {
	exec.Command("kubectl", "-n", namespace,
		"rollout", "undo", "deployment/"+deployment).Run()
}
