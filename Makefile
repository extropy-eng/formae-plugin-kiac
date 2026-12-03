PLUGIN_NAME := $(shell pkl eval -x 'name' formae-plugin.pkl)
PLUGIN_VERSION := $(shell pkl eval -x 'version' formae-plugin.pkl)

.PHONY: all build

all: build

build:
	@mkdir -p schema/pkl && echo "$(PLUGIN_VERSION)" > schema/pkl/VERSION
	go build -trimpath -o bin/$(PLUGIN_NAME) .
