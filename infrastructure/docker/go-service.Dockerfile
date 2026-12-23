FROM golang:1.27-alpine AS builder
ARG SERVICE_NAME
WORKDIR /src

COPY backend/packages/shared-technical-libraries ./backend/packages/shared-technical-libraries
COPY backend/services/${SERVICE_NAME} ./backend/services/${SERVICE_NAME}

WORKDIR /src/backend/services/${SERVICE_NAME}
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service ./cmd/api

FROM alpine:3.21
ARG SERVICE_NAME
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/service /app/service
COPY backend/services/${SERVICE_NAME}/migrations /app/migrations
EXPOSE 8080
ENTRYPOINT ["/app/service"]
