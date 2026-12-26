FROM golang:1.26-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /build

COPY . /build

RUN go mod tidy

RUN go build -gcflags "-l" -ldflags "-w -s" -o beetdrop main.go

FROM python:3-alpine

# beets + plugins used by the config (lastgenre, fetchart extras; filetote
# is third-party)
RUN pip install --no-cache-dir "beets[lastgenre,fetchart]" beets-filetote

# beet picks up config.yaml + library.db from the mounted /config
ENV BEETSDIR=/config

WORKDIR /app

COPY --from=builder /build/beetdrop /app/beetdrop

EXPOSE 8080

VOLUME ["/watch", "/music", "/config"]

ENTRYPOINT [ "/app/beetdrop", "-watch", "/watch", "-db", "/config/library.db" ]
