# Set base image
FROM golang:latest

# Set the Current Working Directory inside the container
WORKDIR /code

# Copy go mod and sum files
COPY . /code

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /main

CMD ["/main"]

