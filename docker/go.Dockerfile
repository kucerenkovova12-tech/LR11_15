# этап 1: компиляция статического бинарника
FROM golang:1.25-alpine AS build
WORKDIR /go/src/courses
COPY go.mod go.sum ./
RUN go mod download
COPY *.go openapi.yaml ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /courses-api .

# этап 2: только бинарник, без компилятора (~20 МБ вместо ~300)
FROM alpine:3.20
RUN addgroup -S go && adduser -S -G go -u 10001 go
COPY --from=build /courses-api /usr/local/bin/courses-api
USER go
ENV GIN_MODE=release
EXPOSE 8091
HEALTHCHECK --interval=10s --timeout=3s --start-period=3s --retries=3 \
  CMD wget -q --spider http://127.0.0.1:8091/ping || exit 1
ENTRYPOINT ["courses-api"]
