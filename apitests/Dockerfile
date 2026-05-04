FROM golang:1.25.0-alpine

WORKDIR /apitests

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["go", "test", ".", "-v"]
