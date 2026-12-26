FROM node:22-alpine AS assets
WORKDIR /app
COPY public/package.json public/package-lock.json ./public/
RUN npm --prefix public ci
COPY public/ ./public/
COPY templates/ ./templates/
RUN npm --prefix public run build

FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /app/public/assets ./public/assets
COPY --from=assets /app/public/.vite ./public/.vite
RUN CGO_ENABLED=0 GOOS=linux go build -tags fs_embed -ldflags="-s -w" -o pastein ./cmd/pastein

FROM alpine:latest
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /app/pastein .
EXPOSE 8282
USER appuser
CMD ["./pastein"]
