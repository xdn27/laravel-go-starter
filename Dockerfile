# syntax=docker/dockerfile:1

# 1. Frontend assets -> public/build
FROM node:24-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# 2. A single static binary, with migrations and views built in
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /src/public/build ./public/build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# 3. Runtime: the binary next to public/ and a writable storage/, as a non-root user
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=nonroot:nonroot storage ./storage

ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000
ENTRYPOINT ["/app/app"]
