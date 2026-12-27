FROM golang:1.26-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /build

COPY . /build

RUN go mod tidy && go build -ldflags "-w -s" .

FROM python:3-alpine

ENV BEETSDIR=/config

RUN pip install --no-cache-dir "beets[lastgenre,fetchart]" beets-filetote

WORKDIR /app

COPY --from=builder --chmod=0755 /build/beetdrop /app/beetdrop

EXPOSE 8080
USER 1000

VOLUME ["/watch", "/music", "/config"]

ENTRYPOINT ["/app/beetdrop"]
CMD [ "-watch", "/watch" ]
