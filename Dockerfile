# Сборка сервисов игрового сервера: docker build --build-arg TARGET=server|stats .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGET=server
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app ./cmd/${TARGET} \
 && mkdir -p /out/data/journals

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
COPY --from=build --chown=65532:65532 /out/data /data
USER nonroot
ENTRYPOINT ["/app", "-config", "/etc/rubezh.env"]
