FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download all 2>/dev/null || true
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o server ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/server ./server

EXPOSE 8080
CMD ["./server"]
