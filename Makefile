MAKEFLAGS += --silent

ldflags := -X 'github.com/ryanmccool/static-comics/constant.BuiltAt=$(shell date -u)'
ldflags += -X 'github.com/ryanmccool/static-comics/constant.BuiltBy=$(shell whoami)'
ldflags += -X 'github.com/ryanmccool/static-comics/constant.Revision=$(shell git rev-parse --short HEAD)'
ldflags += -s
ldflags += -w

build_flags := -ldflags=${ldflags}

all: help

help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build        Build the static-comics binary"
	@echo "  install      Install the static-comics binary"
	@echo "  uninstall    Uninstall the static-comics binary"
	@echo "  test         Run the tests"
	@echo "  help         Show this help message"
	@echo ""

install:
	@go install "$(build_flags)"


build:
	@go build -o static-comics "$(build_flags)"

test:
	@go test ./...

uninstall:
	@rm -f $(shell which static-comics)
