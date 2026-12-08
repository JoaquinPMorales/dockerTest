# Build on Debian 13 (Trixie). Refresh package indexes and install the
# compiler, CMake, pkg-config, and cpp-httplib development files together.
FROM debian:trixie as base
RUN apt-get update && apt-get install -y --no-install-recommends build-essential cmake pkg-config libcpp-httplib-dev

# Copy the build recipe and source into /src before CMake reads them.
WORKDIR /src
COPY CMakeLists.txt worker.cpp ./
# Configure from /src into /src/build, then compile and link the worker.
RUN cmake -S . -B build
RUN cmake --build build

# Use a slim Debian runtime with the shared libraries the binary needs.
FROM debian:trixie-slim as prod
RUN apt-get update && apt-get install -y --no-install-recommends libcpp-httplib0.18 libstdc++6
# Copy only the executable from the builder and launch it directly.
COPY --from=base /src/build/worker /usr/local/bin/worker
ENTRYPOINT [ "/usr/local/bin/worker" ]
