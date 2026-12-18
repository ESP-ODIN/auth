FROM golang:1.27-alpine

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

RUN go install github.com/air-verse/air@v1.68.0

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Tests au build : l'image ne se construit pas si go vet ou un test échoue
# (docker build, docker compose up --build, job CI "docker").
# Les tests qui ont besoin d'une base (DATABASE_URL) sont ignorés ici.
# Pour builder sans tests : docker build --build-arg SKIP_TESTS=true .
ARG SKIP_TESTS=false
RUN if [ "$SKIP_TESTS" != "true" ]; then go vet ./... && go test -count=1 ./...; fi

RUN mkdir -p /app/tmp && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]
