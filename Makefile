.PHONY: default check build image

IMAGE_NAME := gitlab.com/sdv-project-golang/users-cli


default: build

build:
	go build -o users-cli

check:
	golangci-lint run

image:
	docker build -t $(IMAGE_NAME) .
