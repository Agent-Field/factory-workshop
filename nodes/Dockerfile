# One image for every station (coder, reviewer, planner, factory): the Go node,
# plus what its coding agent needs to work on a repository (git, gh, go) and a
# pinned CodeAF harness.
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /out/station .

FROM golang:1.26-bookworm
ARG TARGETARCH
ARG CODEAF_VERSION=v0.8.2
RUN arch="${TARGETARCH:-$(dpkg --print-architecture)}" \
 && apt-get update && apt-get install -y --no-install-recommends ca-certificates curl git \
 && curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg -o /usr/share/keyrings/githubcli.gpg \
 && echo "deb [arch=${arch} signed-by=/usr/share/keyrings/githubcli.gpg] https://cli.github.com/packages stable main" > /etc/apt/sources.list.d/github-cli.list \
 && apt-get update && apt-get install -y --no-install-recommends gh \
 && rm -rf /var/lib/apt/lists/*
# Same pinned CodeAF the AgentField Go SDK would download on first use, baked in
# so the first issue does not wait on a download. Hashes from the SDK's pin.
RUN set -e; arch="${TARGETARCH:-$(dpkg --print-architecture)}"; \
    case "$arch" in \
      amd64) sum=681d9813f2517addc86fb644d313e3f7cf0ab60be708c8e8b13d77fb16a6798c ;; \
      arm64) sum=c6375d58d198d9e1a84880d8b4324ee6c067a0e5e351af115ca5506b1ffa1c78 ;; \
      *) echo "unsupported arch $arch"; exit 1 ;; \
    esac; \
    mkdir -p /root/.agentfield/bin; \
    curl -fsSL -o /root/.agentfield/bin/codeaf "https://github.com/Agent-Field/CodeAF/releases/download/${CODEAF_VERSION}/codeaf-linux-${arch}"; \
    echo "$sum  /root/.agentfield/bin/codeaf" | sha256sum -c -; \
    chmod +x /root/.agentfield/bin/codeaf; \
    echo "$CODEAF_VERSION" > /root/.agentfield/bin/.codeaf.version
ENV PATH="/root/.agentfield/bin:${PATH}" \
    GIT_AUTHOR_NAME="factory" GIT_AUTHOR_EMAIL="factory@users.noreply.github.com" \
    GIT_COMMITTER_NAME="factory" GIT_COMMITTER_EMAIL="factory@users.noreply.github.com"
COPY --from=build /out/station /usr/local/bin/station
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
EXPOSE 8001
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
