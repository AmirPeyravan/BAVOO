FROM golang:1.27-alpine AS builder
ARG SERVICE_NAME
WORKDIR /src

COPY packages/shared-technical-libraries ./packages/shared-technical-libraries
COPY services/${SERVICE_NAME} ./services/${SERVICE_NAME}

WORKDIR /src/services/${SERVICE_NAME}
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service ./cmd/api

FROM alpine:3.21
ARG SERVICE_NAME
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/service /app/service
COPY services/${SERVICE_NAME}/migrations /app/migrations
EXPOSE 8080
ENTRYPOINT ["/app/service"]
