package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func configurePrerequisites(user, host, key string) {
	cmd := `
sudo swapoff -a && sudo sed -i.bak '/swap/s/^/#/' /etc/fstab
sudo tee /etc/modules-load.d/containerd.conf <<EOF
overlay
br_netfilter
EOF
sudo modprobe overlay
sudo modprobe br_netfilter
sudo tee /etc/sysctl.d/kubernetes.conf <<EOT
net.bridge.bridge-nf-call-ip6tables = 1
net.bridge.bridge-nf-call-iptables = 1
net.ipv4.ip_forward = 1
EOT
sudo sysctl --system
`
	runSSH(user, host, key, cmd)
}

func installContainerd(user, host, key string) {
	cmd := `
sudo apt update &&
sudo apt install -y containerd &&
sudo mkdir -p /etc/containerd &&
containerd config default | sudo tee /etc/containerd/config.toml &&
sudo sed -i 's/SystemdCgroup \= false/SystemdCgroup \= true/g' /etc/containerd/config.toml &&
sudo systemctl restart containerd &&
sudo systemctl enable containerd
`
	runSSH(user, host, key, cmd)
}

func configureContainerd() {
	configPath := "/etc/containerd/config.toml"

	fmt.Println("Updating containerd config...")
	if err := UpdateContainerdConfig(configPath); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Restarting containerd...")
	if err := RestartContainerd(); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("✅ SystemdCgroup enabled successfully")
}

func installKubeTools(user, host, key, version string) {
	cmd := fmt.Sprintf(`
set -e

sudo apt update && 
sudo apt-get install -y apt-transport-https ca-certificates curl gpg &&

sudo mkdir -p -m 755 /etc/apt/keyrings &&

[ -f /etc/apt/keyrings/kubernetes-apt-keyring.gpg ] || \
curl -fsSL https://pkgs.k8s.io/core:/stable:/%s/deb/Release.key | \
sudo gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg &&

[ -f /etc/apt/sources.list.d/kubernetes.list ] || \
echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/%s/deb/ /' | \
sudo tee /etc/apt/sources.list.d/kubernetes.list > /dev/null &&

sudo apt update &&

sudo apt install -y kubelet kubeadm kubectl &&

sudo apt-mark hold kubelet kubeadm kubectl &&

sudo systemctl enable --now kubelet
`, version, version)

	runSSH(user, host, key, cmd)
}

func UpdateContainerdConfig(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open config: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	foundOption := false

	for scanner.Scan() {
		line := scanner.Text()

		// Detect existing SystemdCgroup line
		if strings.Contains(line, "SystemdCgroup") {
			line = "            SystemdCgroup = true"
			foundOption = true
		}

		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	// If not found, append under correct section (safe fallback)
	if !foundOption {
		lines = append(lines, "")
		lines = append(lines, "# Added by automation")
		lines = append(lines, "[plugins.\"io.containerd.grpc.v1.cri\".containerd.runtimes.runc.options]")
		lines = append(lines, "    SystemdCgroup = true")
	}

	// Write back to file
	output := strings.Join(lines, "\n")
	err = os.WriteFile(path, []byte(output), 0644)
	if err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func RestartContainerd() error {
	cmd := exec.Command("systemctl", "restart", "containerd")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
