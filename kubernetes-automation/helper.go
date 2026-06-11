package main

import (
	"fmt"
	"os"
	"os/exec"
)

func runSSH(user, host, key, command string) {
	cmd := exec.Command("ssh",
		"-i", key,
		"-o", "StrictHostKeyChecking=no",
		fmt.Sprintf("%s@%s", user, host),
		command,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Println("Error:", err)
	}
}

func setupPasswordlessSudo(user, host, key string) {
	cmd := fmt.Sprintf(`
sudo usermod -aG sudo %s && \
echo "%s ALL=(ALL) NOPASSWD:ALL" | sudo tee /etc/sudoers.d/%s > /dev/null && \
sudo chmod 440 /etc/sudoers.d/%s
`, user, user, user, user)

	runSSH(user, host, key, cmd)
}
