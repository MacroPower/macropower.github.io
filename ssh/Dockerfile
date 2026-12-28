# The image holds the app and the files of the Hugo site that it reads. Build
# it from the root of the repository:
#
#     docker build -f ssh/Dockerfile .
#
# The app compiles on the platform of the builder, so an ARM computer builds the
# linux/amd64 image of Cloudflare Containers without emulation.

# Keep the Go version in sync with devbox.json.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src/ssh
COPY ssh/go.mod ssh/go.sum ./
RUN go mod download
COPY ssh/ ./
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /tui .

# The image has no shell and no other program.
FROM scratch
COPY --from=build /tui /tui
COPY hugo.toml /site/
COPY content/posts/ /site/content/posts/
COPY data/ /site/data/
COPY static/files/ColvinJacobCV.pdf /site/static/files/
USER 65532:65532
EXPOSE 2222
# Only the Durable Object reaches this port. It stores the state before it stops
# the container, and passes it to the next one.
EXPOSE 8080
# Every connection comes from the Durable Object, so the Worker limits the
# connections of each address and -rate is 0.
ENTRYPOINT ["/tui", "-addr", ":2222", "-site", "/site", "-key-env", "SSH_HOST_KEY", "-rate", "0", "-state-addr", ":8080", "-state-env", "SSH_STATE"]
CMD ["-max-sessions", "20"]
