FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /auth ./cmd/server/

FROM scratch
COPY --from=builder /auth /auth
EXPOSE 9001
ENTRYPOINT ["/auth"]
