FROM --platform=$BUILDPLATFORM golang:1.26 AS build
WORKDIR /src
COPY go.mod main.go ./
ARG REVISION=dev
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-X main.revision=${REVISION}" -o /agent .

FROM scratch
COPY --from=build /agent /agent
USER 65532:65532
ENTRYPOINT ["/agent"]
