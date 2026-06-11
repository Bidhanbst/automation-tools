//
// Created by Bidhan Bastola on 02/05/2026.
//

#include "../../include/installation/Config.h"

#include <fstream>
#include <sstream>
#include <iostream>

std::string trim(const std::string& str) {
    size_t first = str.find_first_not_of(" \t");
    size_t last = str.find_last_not_of(" \t");

    if (first == std::string::npos)
        return "";

    return str.substr(first, last - first + 1);
}

std::vector<std::string> split(const std::string& str) {
    std::vector<std::string> result;
    std::stringstream ss(str);
    std::string item;

    while (getline(ss, item, ',')) {
        result.push_back(trim(item));
    }

    return result;
}

Config* LoadConfig(const std::string& filename) {
    std::ifstream file(filename);

    if (!file.is_open()) {
        std::cerr << "Failed to open config file: " << filename << std::endl;
        return nullptr;
    }

    Config* cfg = new Config();

    std::string line;

    while (getline(file, line)) {
        if (line.empty())
            continue;

        size_t pos = line.find('=');

        if (pos == std::string::npos)
            continue;

        std::string key = trim(line.substr(0, pos));
        std::string value = trim(line.substr(pos + 1));

        if (key == "MASTER")
            cfg->master = value;
        else if (key == "WORKERS")
            cfg->workers = split(value);
        else if (key == "SSH_USER")
            cfg->sshUser = value;
        else if (key == "SSH_KEY")
            cfg->sshKey = value;
        else if (key == "K8S_VERSION")
            cfg->k8sVersion = value;
        else if (key == "PASSWORD")
            cfg->password = value;
    }

    file.close();
    return cfg;
}