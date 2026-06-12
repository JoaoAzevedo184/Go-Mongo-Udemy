# build
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/notesapp ./cmd/notesapp

# runtime
FROM alpine:3.20
RUN adduser -D -u 10001 app
COPY --from=build /bin/notesapp /bin/notesapp
COPY web /web
USER app
EXPOSE 8080
ENTRYPOINT ["/bin/notesapp"]
