package main

import (
	"deployment-automation/database"
	"deployment-automation/internal/config"
	"deployment-automation/internal/pipeline"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/ssh"
)

func main() {
	var num int
	fmt.Println("Select any number:")
	fmt.Println("1. Deploy on a server")
	fmt.Println("2. Execute SSH on server")
	fmt.Println("3. Creating a DigitalOcean instance")
	fmt.Println("4. Create a self managed Kubernetes cluster")
	fmt.Println("5. Update a server details on the database")
	fmt.Scan(&num)

	switch num {
	case 1:
		fmt.Println("Starting deployment on the server")
		deploy()
	case 2:
		fmt.Println("Executing SSH on the server")
		executeSSH()
	case 3:
		fmt.Println("Creating a DigitalOcean droplet using API")
	case 4:
		fmt.Println("Creating Self-Managed Kubernetes Cluster on DigitalOcean")
	case 5:
		fmt.Println("Update a server details on the database")
		database.UpdateServer()
	}
}

func executeSSH() {
	fmt.Println("Showing list of servers you can connect to")
	database.ListServers()
	fmt.Print("\nSelect Server ID: ")
	var choice int
	fmt.Scanln(&choice)

	server, err := database.GetServerByID(choice)
	if err != nil {
		log.Fatal("Server not found")
	}

	err = connectSSH(server)
	if err != nil {
		log.Fatal("SSH connection failed:", err)
	}
}

func deploy() {
	cfg, err := config.LoadConfig("deploy.yaml")
	if err != nil {
		log.Fatal(err)
	}
	if err := pipeline.Run(cfg); err != nil {
		log.Fatal("deployment failed...", err)
	}
	log.Println("deployment succeeded")
}

func connectSSH(s database.Server) error {
	config := &ssh.ClientConfig{
		User: s.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(s.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	address := fmt.Sprintf("%s:%s", s.IP, s.Port)

	// Connect to SSH server
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		log.Fatalf("Failed to dial: %s", err)
	}
	defer client.Close()

	// Create session
	session, err := client.NewSession()
	if err != nil {
		log.Fatalf("Failed to create session: %s", err)
	}
	defer session.Close()

	session.Stdout = os.Stdout
	session.Stderr = os.Stderr
	session.Stdin = os.Stdin

	session.Run("/bin/bash")

	return nil
}
