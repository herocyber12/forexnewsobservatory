FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/forex-news-bot .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/forex-news-bot /usr/local/bin/forex-news-bot
ENV TZ=Asia/Jakarta
VOLUME /data
ENTRYPOINT ["forex-news-bot"]
