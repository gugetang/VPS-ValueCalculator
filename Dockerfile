FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod main.go index.html ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /app /usr/local/bin/app
ENV PORT=6699
EXPOSE 6699
CMD ["app"]
