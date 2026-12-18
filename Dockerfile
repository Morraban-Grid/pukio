# Stage 1: build the SPA
FROM node:22-alpine AS web
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: build the Go binary (pure Go, no CGO)
FROM golang:1.24-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /pukio ./cmd/pukio

# Stage 3: minimal runtime
FROM alpine:3.20
RUN adduser -D pukio && mkdir /data && chown pukio /data
USER pukio
COPY --from=api /pukio /usr/local/bin/pukio
COPY --from=web /web/dist /srv/pukio
# No demo data or demo users by default: set PUKIO_ADMIN_USER / PUKIO_ADMIN_PASSWORD, or read the
# generated admin password from the first startup log. Use PUKIO_SEED=true only for demos.
ENV PUKIO_ADDR=:8080 PUKIO_DB=file:/data/pukio.db PUKIO_STATIC_DIR=/srv/pukio PUKIO_SEED=false
VOLUME /data
EXPOSE 8080
CMD ["pukio"]
