FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/catalog-service ./cmd/server


FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/catalog-service /catalog-service
USER nonroot:nonroot
EXPOSE 8083
ENTRYPOINT ["/catalog-service"]
