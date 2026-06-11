
// Created by Bidhan Bastola on 04/05/2026.


#include "../../include/installation/prerequisites.h"

#include <fstream>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

#include "../../include/installation/SSH.h"

void configurePrerequisites(
    const std::string& user,
    const std::string& host,
    const std::string& key
    ) {

    const std::string dir = "/etc/modules-load.d";

    const std::string path = dir + "/containerd.conf";

    // Check directory exists

    if (!std::filesystem::exists(dir)) {

        std::cerr << "Directory does not exist: " << dir << "\n";

        return;

    }

    std::ofstream file1(path);

    if (!file1.is_open()) {

        std::cerr << "Failed to open file: " << path << "\n";

        std::cerr << "Run with sudo.\n";

        return;

    }

    file1 << "overlay\n";

    file1 << "br_netfilter\n";

    file1.close();

    std::cout << "File written successfully: " << path << "\n";


    // std::ofstream file2("/etc/sysctl.d/kubernetes.conf");
    // if (file2.is_open()) {
    //     std::cerr << "Failed to open file\n";
    //     return;
    // }
    // file2 << "net.bridge.bridge-nf-call-ip6tables=1\n";
    // file2 << "net.bridge.bridge-nf-call-iptables=1\n";
    // file2 << "net.ipv4.ip_forward=1\n";
    //
    // std::cout << "File2 written successfully\n";
    //
    // cmd << R"(
    //     sudo swapoff -a && sudo sed -i.bak '/swap/s/^/#/' /etc/fstab
    //     sudo modprobe overlay
    //     sudo modprobe br_netfilter
    //     sudo sysctl --system
    // )";


    // runSSH(user, host, key, cmd.str());
}

void installContainerd(
    const std::string& user,
    const std::string& host,
    const std::string& key
    ) {
    std::stringstream cmd;
    cmd << R"("
        sudo apt update &&
        sudo apt install -y containerd &&
        sudo mkdir -p /etc/containerd &&
        containerd config default | sudo tee /etc/containerd/config.toml &&
        sudo sed -i 's/SystemdCgroup \= false/SystemdCgroup \= true/g' /etc/containerd/config.toml &&
        sudo systemctl restart containerd &&
        sudo systemctl enable containerd
        )";

    runSSH(user, host, key, cmd.str());
}

void configureContainerd() {
    std::string configPath = "/etc/containerd/config.toml";

    std::cout << "Updating containerd config..." << std::endl;
    if (!UpdateContainerdConfig(configPath)) {
        std::cout << "Failed to update containerd config" << std::endl;
        return;
    }

    std::cout << "Restarting containerd..." << std::endl;
    if (!RestartContainerd()) {
        std::cout << "Failed to restart containerd" << std::endl;
        return;
    }
    std::cout << "SystemdCgroup enabled successfully" << std::endl;
}

bool UpdateContainerdConfig(
    const std::string& path
    ) {
    std::ifstream file(path);
    if (!file.is_open()) {
        std::cerr << "Error opening file " << path << std::endl;
        return false;
    }

    std::vector<std::string> lines;
    std::string line;
    bool foundOption=false;

    while (std::getline(file, line)) {
        if (line.find("SystemdCgroup") != std::string::npos) {
            line = "       SystemCgroup = true";
            foundOption=true;
        }
        lines.push_back(line);
    }
    file.close();

    if (!foundOption) {
        lines.push_back("");
        lines.push_back("# Added by automation");
        lines.push_back("[plugins.\"io.containerd.grpc.v1.cri\".containerd.runtimes.runc.options]");
        lines.push_back("    SystemdCgroup = true");
    }

    std::ofstream outFile(path);
    if (!outFile.is_open()) {
        std::cerr << "Error opening file " << path << std::endl;
        return false;
    }

    for (const auto& l : lines) {
        outFile << l << "\n";
    }
    outFile.close();
    return true;
}

bool RestartContainerd() {
    int result = system("sudo systemctl restart containerd");
    if (result != 0) {
            std::cerr << "Failed to restart containerd" << std::endl;
        return false;
    }
    return true;
}

void installKubeTools(const std::string &user, const std::string &host, const std::string &key, const std::string &version) {
    std::stringstream cmd;

    cmd << R"(set -e

        sudo apt update &&

        sudo apt-get install -y apt-transport-https ca-certificates curl gpg &&

        sudo mkdir -p -m 755 /etc/apt/keyrings &&

        [ -f /etc/apt/keyrings/kubernetes-apt-keyring.gpg ] || \

        curl -fsSL https://pkgs.k8s.io/core:/stable:/)"

                << version

                << R"(/deb/Release.key | \

        sudo gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg &&

        [ -f /etc/apt/sources.list.d/kubernetes.list ] || \

        echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/)"

                << version

                << R"(/deb/ /' | \

        sudo tee /etc/apt/sources.list.d/kubernetes.list > /dev/null &&

        sudo apt update &&

        sudo apt install -y kubelet kubeadm kubectl &&

        sudo apt-mark hold kubelet kubeadm kubectl &&

        sudo systemctl enable --now kubelet

        )";

    runSSH(user, host, key, cmd.str());
}



