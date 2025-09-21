# syntax=docker/dockerfile:1
FROM golang:1.22 as build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build -o /out/captcha ./cmd/captcha

FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /app
COPY --from=build /out/captcha /app/captcha
COPY web /app/web
EXPOSE 8080
EXPOSE 38000-40000
ENV HTTP_PORT=8080
CMD ["/app/captcha"]
