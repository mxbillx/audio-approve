FROM golang:1.27-alpine AS build
WORKDIR /src
# Контекст сборки — корень монорепо: общий go.mod и pkg/ рядом с сервисом.
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/auth ./services/auth
RUN CGO_ENABLED=0 go build -o /out/auth ./services/auth/cmd/auth

FROM alpine:3.21
# ca-certificates: исходящий HTTPS к API почтового сервиса.
RUN apk add --no-cache ca-certificates && adduser -D app
USER app
WORKDIR /app
COPY --from=build /out/auth .
ENTRYPOINT ["./auth"]
