FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /wallet .

FROM alpine:3.23
COPY --from=build /wallet /usr/local/bin/wallet
USER 65534
ENTRYPOINT ["/usr/local/bin/wallet"]
