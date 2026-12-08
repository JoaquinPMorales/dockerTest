cmake_minimum_required(VERSION 3.16)

project(word_count_worker LANGUAGES CXX)

find_package(PkgConfig REQUIRED)
pkg_check_modules(HTTPLIB REQUIRED IMPORTED_TARGET cpp-httplib)

add_executable(worker worker.cpp)
target_compile_features(worker PRIVATE cxx_std_17)
target_link_libraries(worker PRIVATE PkgConfig::HTTPLIB)
