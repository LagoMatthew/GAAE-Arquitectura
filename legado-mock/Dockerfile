FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -mod=mod -trimpath -o /app .
FROM alpine:3.21
RUN adduser -D lab
USER lab
COPY --from=build /app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
