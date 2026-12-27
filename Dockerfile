FROM node:22-alpine AS web
WORKDIR /build/web
COPY web/package*.json ./
RUN npm ci
COPY web/index.html web/tsconfig.json web/vite.config.ts ./
COPY web/src ./src
COPY web/public ./public
RUN npm run build

FROM golang:1.26-alpine AS server
WORKDIR /build/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/*.go ./
COPY server/data ./data
COPY --from=web /build/server/webdist ./webdist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/langshoot ./

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
COPY --from=server /out/langshoot /usr/local/bin/langshoot
USER nobody
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/langshoot"]
