FROM golang:1.27.3-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/proxy . \
    && CGO_ENABLED=0 go build -trimpath -o /out/token ./cmd/token

FROM alpine:3.22
RUN adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/proxy /out/token /app/
USER app
EXPOSE 8080
ENTRYPOINT ["/app/proxy"]
