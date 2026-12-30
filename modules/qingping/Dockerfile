FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /qingping . && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /qingping /qingping
COPY --from=build --chown=nonroot:nonroot /data /data
ENV DATA_DIR=/data
VOLUME /data
ENTRYPOINT ["/qingping"]
