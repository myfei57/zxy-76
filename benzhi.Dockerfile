FROM golang:1.23 AS builder
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /out/papermill ./cmd/papermill

FROM golang:1.23
WORKDIR /app
COPY --from=builder /src/go.mod /src/go.sum ./
COPY --from=builder /src/vendor ./vendor
COPY --from=builder /src/cmd ./cmd
COPY --from=builder /src/internal ./internal
COPY --from=builder /out/papermill /usr/local/bin/papermill
COPY --from=builder /src/web ./web
ENV GOPROXY=off GOSUMDB=off
CMD ["papermill"]
