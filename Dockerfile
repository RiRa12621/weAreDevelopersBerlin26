FROM golang:1.25 AS builder

WORKDIR /src

COPY . .

RUN CGO_ENABLED=0 go build -o /demo .

FROM gcr.io/distroless/static-debian12

COPY --from=builder /demo /demo

ENTRYPOINT ["/demo"]