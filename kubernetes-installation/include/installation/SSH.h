//
// Created by Bidhan Bastola on 03/05/2026.
//

#ifndef KUBERNETES_INSTALLATION_SSH_H
#define KUBERNETES_INSTALLATION_SSH_H
#include <string>

void setupPasswordlessSudo(
    const std::string& user,
    const std::string& host,
    const std::string& key,
    const std::string& password
    );

void runSSH(
    const std::string& user,
    const std::string& host,
    const std::string& key,
    const std::string& command
);

#endif //KUBERNETES_INSTALLATION_SSH_H
