FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go test -c -o /api-tests ./tests

FROM alpine:3
COPY --from=build /api-tests /usr/local/bin/api-tests
ENTRYPOINT ["/usr/local/bin/api-tests"]
CMD ["-test.v", "-test.count=1"]
