cmake_minimum_required(VERSION 4.0)
project(kubernetes_installation)

set(CMAKE_CXX_STANDARD 23)

configure_file(${CMAKE_SOURCE_DIR}/.env ${CMAKE_BINARY_DIR}/.env COPYONLY)


add_executable(kubernetes_installation main.cpp
        include/installation/Config.h
        src/installation/Config.cpp
        include/installation/SSH.h
        src/installation/SSH.cpp
        include/installation/prerequisites.h
        src/installation/prerequisites.cpp)
