FROM --platform=$BUILDPLATFORM golang:1.19 as build

WORKDIR /src

ADD go.mod /src/
ADD go.sum /src/
RUN go mod download

ADD . /src/
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH make all

FROM alpine:3.17
COPY --from=build /src/build/codeowners-verifier /usr/local/bin

CMD ["codeowners-verifier", "help" ]
