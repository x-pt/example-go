FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o /app/bin/example-go .

FROM gcr.io/distroless/static-debian13:nonroot

LABEL author="X Author Name"

COPY --from=builder /app/bin/example-go /example-go

USER nonroot:nonroot

ENTRYPOINT ["/example-go"]
