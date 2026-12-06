# Frontend: React (Vite) -> frontend/dist, embedded into the Go binary
FROM node:26-slim AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Server (cgo for go-sqlite3; same Debian release as the runtime image)
FROM golang:1.27-trixie AS builder
WORKDIR /src
RUN apt-get update && apt-get install -y git-lfs && git lfs install --skip-repo
RUN curl -fL https://github.com/bond-lab/wnja/releases/download/v1.1/wnjpn.db.gz | gunzip > /wnjpn.db
# go.mod pins golem to this commit; its master has moved to a v4 layout
RUN git clone https://github.com/aaaton/golem.git golem && git -C golem checkout a9f1a1b6b185
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/dist ./frontend/dist
RUN go build -o /webapp .

FROM debian:trixie-slim
WORKDIR /app
COPY --from=builder /webapp /wnjpn.db ./
# Mount the index at /app/zenrei.idx (built by cmd/zenrei-index; see README).
# Set ZENREI_ADDR to change the listen address (default :8080).
EXPOSE 8080
CMD ["./webapp"]
