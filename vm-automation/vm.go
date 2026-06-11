package main

import (
	"fmt"
	"os/exec"
)

func run(cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	out, err := c.CombinedOutput()
	fmt.Printf(">> %s %v\n%s\n", cmd, args, string(out))
	return err
}

func CreateVM() {
	var vmName string
	fmt.Print("Enter the vm name")
	fmt.Scan(&vmName)
	ovaPath := "/Users/bidhanbastola/all/learning/custom-ovafiles/ubuntu.ova"

	// 1️⃣ Import OVA
	if err := run("VBoxManage", "import", ovaPath, "--vsys", "0", "--vmname", vmName); err != nil {
		panic(err)
	}

	// Modify VM to use NIC
	if err := run("VBoxManage", "modifyvm", vmName,
		"--nic1", "natnetwork",
		"--natnet1", "NatNetwork",
		"--nic2", "hostonlynet",
		"--hostonlynet2", "HostNetwork",
	); err != nil {
		panic(err)
	}
	fmt.Println("✅ VM created successfully")

	fmt.Println("The VM specifications is:")
	fmt.Printf("Memory = %d MB\nCPU = %d core\nStorage = %d GB\n", 2048, 2, 15)
	fmt.Println("Do you want to change the specifications.y for Yes and n for No ")
	var input string
	fmt.Scan(&input)
	if input == "y" {
		fmt.Println("Enter the memory you want to change")
		var memory string
		fmt.Scan(&memory)
		fmt.Println("Enter the CPU you want to change")
		var cpu string
		fmt.Scan(&cpu)
		run("VBoxManage", "modifyvm", vmName,
			"--cpus", cpu,
			"--memory", memory,
		)
		fmt.Println("✅ VM created with custom specifications successfully")

	} else {
		fmt.Println("No changes applied on VMs specifications")
	}
}
