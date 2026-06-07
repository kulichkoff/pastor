FROM golang:1.26-alpine AS builder

ARG SERVICE
ARG PORT

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /service ./cmd/${SERVICE}


FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /service /app/service

RUN adduser -D pastor && chown -R pastor /app
USER pastor

EXPOSE ${PORT}
ENTRYPOINT ["/app/service"]
