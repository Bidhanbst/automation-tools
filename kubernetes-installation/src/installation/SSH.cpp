//
// Created by Bidhan Bastola on 03/05/2026.
//

#include <iostream>
#include <sstream>
#include <string>

void runSSH(
    const std::string& user,
    const std::string& host,
    const std::string& key,
    const std::string& command
    ) {
    std::stringstream ss;

    ss << "ssh "
       << "-i " << key << " "
       << "-o StrictHostKeyChecking=no "
       << user << "@" << host << " "
       << "\"" << command << "\" ";

    std::string sshCommand = ss.str();

    int result = system(sshCommand.c_str());

    if (result != 0) {
        std::cerr << "Error while running ssh command: " << sshCommand << std::endl;
    }
}

void setupPasswordlessSudo(
    const std::string& user,
    const std::string& host,
    const std::string& key,
    const std::string& password
    ) {
    std::stringstream cmd;

    cmd
            << "echo '" << password << "' | sudo -S usermod -aG sudo " << user << " && "
            << "echo '" << password << "' | sudo -S tee /etc/sudoers.d/" << user
            << " > /dev/null <<< '"
            << user
            << " ALL=(ALL) NOPASSWD:ALL' && "
            << "echo '" << password << "' | sudo -S chmod 440 /etc/sudoers.d/" << user;
    runSSH(user, host, key, cmd.str());
}
