# Stage 1: Build React 19 + Vite Studio UI
FROM node:22-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build pure-Go single binary (zero CGO) embedding UI + 10 .cbox bundles
FROM golang:1.26-alpine AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/chronobox ./cmd/chronobox

# Stage 3: Minimal distroless runtime image
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go-builder /out/chronobox /usr/local/bin/chronobox
EXPOSE 8080 4318
ENTRYPOINT ["/usr/local/bin/chronobox"]
CMD ["serve", "--addr", ":8080", "--otlp-addr", ":4318"]
