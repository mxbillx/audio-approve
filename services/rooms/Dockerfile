FROM golang:1.27-alpine AS build
WORKDIR /src
# Контекст сборки — корень монорепо: общий go.mod и pkg/ рядом с сервисом.
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/rooms ./services/rooms
RUN CGO_ENABLED=0 go build -o /out/rooms ./services/rooms/cmd/rooms

FROM alpine:3.21
# ca-certificates: исходящий HTTPS к Object Storage (presigned URL и HEAD оригиналов).
RUN apk add --no-cache ca-certificates && adduser -D app
USER app
WORKDIR /app
COPY --from=build /out/rooms .
ENTRYPOINT ["./rooms"]
