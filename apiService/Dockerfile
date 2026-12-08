# Prepare the source in a Go image that matches the version in go.mod.
FROM golang:1.25.5 AS base
WORKDIR /src
# Copy the module definition and entry point into /src. The broader COPY also
# includes those files, plus any other files from the API build context.
COPY go.mod main.go ./
COPY . .

# Inherit /src and its files from base. The final dot builds that Go package;
# disabling CGO lets this binary run without a dynamic loader in scratch.
FROM base AS build-server
RUN CGO_ENABLED=0 go build -o /bin/server .

# Start with an empty runtime image and copy only the compiled executable.
FROM scratch AS prod
COPY --from=build-server /bin/server /bin/
# Start the executable directly; scratch has no shell.
ENTRYPOINT [ "/bin/server" ]
