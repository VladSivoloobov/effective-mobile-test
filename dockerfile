FROM golang:1.26.5-alpine

COPY . /app
WORKDIR /app

RUN go build ./cmd/effective-mobile-test/

ENTRYPOINT [ "./effective-mobile-test" ]
