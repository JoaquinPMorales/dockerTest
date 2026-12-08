# Docker multi-app test

A two-service word counter. The Go API accepts plain text at `POST /count` and forwards it to the C++ worker, which returns the count as JSON.

Run the commands below from the project root on Debian.

## C++ worker

Install the build tools and library once:

```bash
sudo apt install build-essential cmake pkg-config libcpp-httplib-dev
```

Configure and build the first time:

```bash
cmake -S worker -B build/worker
cmake --build build/worker
```

`-S worker` points to `worker/CMakeLists.txt`; `-B build/worker` sets the output directory. After editing `worker.cpp`, run only `cmake --build build/worker`. The build tool recompiles what changed. Configure again if you use a new build directory or want to change configuration options. With the default CMake setup, building also picks up changes to `CMakeLists.txt` automatically.

Run the binary:

```bash
./build/worker/worker
```

The worker listens on port `8081` and handles `POST /count`. Press `Ctrl+C` to stop it.

## Go API

With Go installed, build the executable from the project root:

```bash
mkdir -p build/api
(cd apiService && go build -o ../build/api/api .)
```

`go build .` builds the package in `apiService/`, where `go.mod` lives. The `-o` flag writes the executable to `build/api/api`; building does not start the server. Run the same command after changing the Go code.

Start the compiled API:

```bash
./build/api/api
```

For quick development, `go run .` can build and start it in one step instead:

```bash
cd apiService
go run .
```

From another terminal, confirm the API is up:

```bash
curl -i http://127.0.0.1:8080/health
```

Expect `200 OK`, even when the worker is offline. The API calls `http://worker:8081/count`; Compose resolves `worker` on its shared network. Use Compose to test the full request path.

## Go API in Docker

From the project root, build the image and run the container:

```bash
docker build -t docker-test-api ./apiService
docker run --rm -p 127.0.0.1:8080:8080 docker-test-api
```

Stop the local Go API first if it already uses port `8080`. In another terminal, check the container:

```bash
curl -i http://127.0.0.1:8080/health
```

Expect `200 OK` without the worker. Press `Ctrl+C` in the `docker run` terminal to stop the container; `--rm` removes it. This checks only the API container, not the two-service setup.

## Run both services with Docker Compose

From the project root, stop any standalone API already using host port `8080`, then validate the configuration and start both services:

```bash
docker compose config --quiet
docker compose up --build -d
docker compose ps
```

Only `api-counter` publishes a host port (`8080`). The worker is reachable from the API on the shared Compose network. Check both endpoints:

```bash
curl -i http://127.0.0.1:8080/health
curl -i -H 'Content-Type: text/plain' \
  --data-binary 'docker makes apps portable' http://127.0.0.1:8080/count
```

Both should return `200 OK`; `/count` should include `{"words":4}`. To test failure and recovery, run `docker compose stop worker`, then repeat both requests: `/count` should return `502` and `/health` should still return `200`. Run `docker compose start worker` and repeat `/count` to confirm it recovers.

```bash
docker compose logs --tail=50 api-counter worker
docker compose down
```

Use `logs` to troubleshoot and `down` to remove the project's containers and network when finished.
