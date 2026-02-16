# docker build --no-cache -t fibarium-static:latest -f Dockerfile .

ARG GO_VERSION=1.24.3

# First stage: build the executable.
FROM golang:${GO_VERSION}-bullseye AS builder
WORKDIR /build
COPY ./ ./
ARG GITLAB_ACCESS_USER="gitlab-ci-token"
ARG GITLAB_ACCESS_TOKEN
RUN git config --global --add url."https://${GITLAB_ACCESS_USER}:${GITLAB_ACCESS_TOKEN}@gitlab.com/".insteadOf "https://gitlab.com/"
RUN CGO_ENABLED=0 go build -o /build/server ./cmd/server

FROM alpine:3.20.2  AS final
WORKDIR /
RUN addgroup -g 1001 appuser && \
    adduser -S -u 1001 -G appuser appuser
USER appuser
COPY --from=builder --chown=appuser:appuser /build/server /server
COPY --from=builder --chown=appuser:appuser /build/static /static
CMD ["/server"]
