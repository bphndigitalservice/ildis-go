# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend
WORKDIR /src

COPY package.json package-lock.json ./
RUN HUSKY=0 npm ci

COPY tsconfig.json vite.config.ts ./
COPY public ./public
COPY resources ./resources
RUN npm run build && rm -f public/hot

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS backend
WORKDIR /src

ARG TARGETOS
ARG TARGETARCH

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/app . \
    && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/healthcheck ./cmd/healthcheck \
    && mkdir -p /out/storage/app/public /out/storage/framework/sessions /out/storage/framework/cache /out/storage/logs

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app

COPY --from=backend --chown=65532:65532 /out/app ./app
COPY --from=backend --chown=65532:65532 /out/healthcheck ./healthcheck
COPY --from=frontend --chown=65532:65532 /src/public ./public
COPY --from=backend --chown=65532:65532 /out/storage ./storage

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

USER 65532:65532
EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/app/healthcheck"]

ENTRYPOINT ["/app/app"]
CMD ["serve"]
