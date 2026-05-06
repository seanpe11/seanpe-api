FROM golang:1.24-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o seanpe-api cmd/server/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /app/seanpe-api /usr/local/bin/seanpe-api
EXPOSE 8080
ENTRYPOINT ["seanpe-api"]
