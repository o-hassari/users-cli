FROM golang:1-alpine as builder

RUN apk --no-cache --no-progress add ca-certificates tzdata make \
    && update-ca-certificates \
    && rm -rf /var/cache/apk/*

WORKDIR /go/src/users-cli

# Download go modules
COPY go.mod .
COPY go.sum .

RUN go mod download -x
#RUN mkdir ./secrets

COPY . .

RUN make build

# Create a minimal container to run a Golang static binary
FROM scratch

COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /go/src/users-cli/.env .
COPY --from=builder /go/src/users-cli/users-cli .
COPY --from=builder /go/src/users-cli/secrets.json .
#COPY --from=builder /go/src/users-cli/secrets .

ENTRYPOINT ["/users-cli"]
EXPOSE 3000
