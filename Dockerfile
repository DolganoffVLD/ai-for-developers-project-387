# Один контейнер: Go-сервер отдаёт /api и встроенный SPA на 0.0.0.0:$PORT (docs/adr/0002).
# Версии Node и Go совпадают с mise.toml.

FROM node:26.14.0-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
COPY frontend/package.json frontend/
RUN npm ci --workspace frontend --include-workspace-root=false
COPY frontend/ frontend/
RUN npm run build --workspace frontend

FROM golang:1.27.4 AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/frontend/dist/ internal/web/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=backend /server /server
ENV PORT=8080
# База эфемерна (docs/adr/0003); /tmp доступен на запись пользователю nonroot.
ENV DATABASE_PATH=/tmp/app.db
EXPOSE 8080
ENTRYPOINT ["/server"]
