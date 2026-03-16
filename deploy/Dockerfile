FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/inbox ./cmd/inbox

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/inbox /app/inbox
CMD ["/app/inbox"]
