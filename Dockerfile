FROM golang:1.23-alpine AS build

RUN apk add --no-cache ca-certificates

WORKDIR /src/backend
COPY backend/go.mod ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/opalchat ./cmd/server

FROM alpine:3.20

RUN adduser -D -H opalchat \
	&& mkdir -p /app/uploads \
	&& chown -R opalchat /app

WORKDIR /app
COPY --from=build /bin/opalchat /app/opalchat

ENV ENV=PROD
ENV PORT=8080
ENV MEDIA_DIR=/app/uploads

EXPOSE 8080

USER opalchat
CMD ["/app/opalchat"]
