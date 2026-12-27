FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
# opsx passes the commit as OPSX_GIT_COMMIT; it becomes the version the page shows.
ARG OPSX_GIT_COMMIT=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(echo "$OPSX_GIT_COMMIT" | cut -c1-10)" -o /hello .

FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=build /hello /hello
USER 10001
EXPOSE 8080
ENTRYPOINT ["/hello"]
