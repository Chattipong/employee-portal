FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/user-service ./cmd/server

RUN mkdir -p /data/uploads

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build --chown=nonroot:nonroot /data /data
COPY --from=build /out/user-service /user-service
USER nonroot:nonroot
EXPOSE 8081
ENTRYPOINT ["/user-service"]
