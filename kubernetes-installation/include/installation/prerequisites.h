//
// Created by Bidhan Bastola on 04/05/2026.
//

#ifndef KUBERNETES_INSTALLATION_PREREQUISITES_H
#define KUBERNETES_INSTALLATION_PREREQUISITES_H
#include <string>

void configurePrerequisites(
    const std::string& user,
    const std::string& host,
    const std::string& key
    );

void installContainerd(
    const std::string& user,
    const std::string& host,
    const std::string& key
    );

void configureContainerd();

bool UpdateContainerdConfig(
    const std::string& path
    );

bool RestartContainerd();

void installKubeTools(
    const std::string& user,
    const std::string& host,
    const std::string& key,
    const std::string& version
    );

#endif //KUBERNETES_INSTALLATION_PREREQUISITES_H