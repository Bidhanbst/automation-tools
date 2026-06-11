#include <iostream>
#include <vector>
#include "include/installation/Config.h"
#include "include/installation/prerequisites.h"
#include "include/installation/SSH.h"

int main() {
    Config* cfg = LoadConfig(".env");

    if (cfg == nullptr) {
        std::cout << "Error loading config" << std::endl;
        return 1;
    }

    std::vector<std::string> nodes;
    nodes.push_back(cfg->master);

    nodes.insert(
        nodes.end(),
        cfg->workers.begin(),
        cfg->workers.end()
    );

    for (const auto& node : nodes) {
        std::cout << "********** Configuring **********" << node << std::endl;
        // setupPasswordlessSudo(cfg->sshUser, node, cfg->sshKey, cfg->password);
        configurePrerequisites(cfg->sshUser,node,cfg->sshKey);
        // installContainerd(cfg->sshUser, node, cfg->sshKey);
        // installKubeTools(cfg->sshUser, node, cfg->sshKey, cfg->k8sVersion);
    }
}
