//
// Created by Bidhan Bastola on 02/05/2026.
//

#ifndef KUBERNETES_INSTALLATION_CONFIG_H
#define KUBERNETES_INSTALLATION_CONFIG_H

#include <string>
#include <vector>

struct Config {
    std::string master;
    std::vector<std::string> workers;
    std::string sshUser;
    std::string sshKey;
    std::string k8sVersion;
    std::string password;
};

Config* LoadConfig(const std::string& filename);

#endif
