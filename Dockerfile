# Três estágios: build, teste (a CI e você rodam `docker build --target teste .`)
# e a imagem final, sem shell, só com o binário.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM build AS teste
RUN CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSAO=dev
ENV VERSAO=${VERSAO}
COPY --from=build /out/app /app
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app"]
