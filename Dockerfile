# The frontend build output is platform independent, so build it once natively
FROM --platform=$BUILDPLATFORM node:24-slim AS frontend

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Cross compile on the build platform instead of emulating the target
FROM --platform=$BUILDPLATFORM golang:1.27 AS backend

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT

WORKDIR /usr/src/app

COPY go.mod go.sum .
RUN go mod download

COPY go go
COPY main.go .
COPY --from=frontend /app/dist dist

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags="-s -w" -o /app

FROM scratch

# Needed for https webhook URLs
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=backend /app /usr/bin/app

# db.sqlite is created in the working directory
WORKDIR /usr/src/app

EXPOSE 1090/tcp

CMD ["/usr/bin/app"]
