# Build reproducible de UMBRA (motor Go + visor Nuxt en un único contenedor).
# Uso:
#   docker build -t umbra .
#   docker run --rm -p 3000:3000 umbra

FROM golang:1.27-alpine AS engine-builder
WORKDIR /src/engine
COPY engine/go.mod engine/go.sum ./
RUN go mod download
COPY engine/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/umbra ./cmd/umbra

FROM node:24-alpine AS web-builder
WORKDIR /src/web
RUN corepack enable && corepack prepare pnpm@12.9.0 --activate
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

FROM node:24-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production \
    HOST=0.0.0.0 \
    PORT=3000
COPY --from=engine-builder /out/umbra /usr/local/bin/umbra
COPY --from=web-builder /src/web/.output ./.output
EXPOSE 3000
CMD ["/bin/sh", "-c", "/usr/local/bin/umbra -addr 127.0.0.1:8080 & exec node /app/.output/server/index.mjs"]
