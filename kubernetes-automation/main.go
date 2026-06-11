package main

import "fmt"

func main() {
	cfg, err := LoadConfig(".env")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	nodes := append([]string{cfg.Master}, cfg.Workers...)

	fmt.Println("Master:", cfg.Master)
	fmt.Println("Workers:", cfg.Workers)
	fmt.Println("User:", cfg.SSHUser)
	fmt.Println("Key:", cfg.SSHKey)
	fmt.Println("All Nodes:", nodes)

	for _, node := range nodes {
		setupPasswordlessSudo(cfg.SSHUser, node, cfg.SSHKey)
		//configurePrerequisites(cfg.SSHUser, node, cfg.SSHKey)
		//installContainerd(cfg.SSHUser, node, cfg.SSHKey)
		installKubeTools(cfg.SSHUser, node, cfg.SSHKey, cfg.K8sVersion)
	}
}
