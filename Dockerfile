# cammap-share: a single static Go binary in a scratch image.
# Shares live in the directory named by SHARE_DIR (default /data),
# which deployment mounts as a persistent volume.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/cammap-share .

FROM scratch
COPY --from=build /out/cammap-share /cammap-share
EXPOSE 8080
ENV PORT=8080 SHARE_DIR=/data SHARES_OPEN=true
ENTRYPOINT ["/cammap-share"]
