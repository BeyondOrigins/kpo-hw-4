FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /payment-service ./cmd/payment-service

FROM alpine:3
COPY --from=build .payment-service /usr/local/bin/payment-service
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/payment-service"]