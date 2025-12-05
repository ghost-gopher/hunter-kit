# Makefile для hunter-kit

GO ?= go
CMD := ./cmd
BUILD := ./build
PKG_DAEMON := ./pkg/daemon


.PHONY: run build test test-all test-daemon test-daemon-race test-race

## Запуск демона (dev-режим)
run:
	$(GO) run $(CMD)

## Сборка binary hunter
build:
	@mkdir -p $(BUILD)/
	$(GO) build -o $(BUILD)/hunter $(CMD)

## Запустить все тесты проекта
test-all:
	$(GO) test ./...

## Сокращённый alias
test: test-all

## Тесты только пакета daemon
test-daemon:
	$(GO) test $(PKG_DAEMON) -v

## Тесты демона c -race
test-daemon-race:
	$(GO) test -race $(PKG_DAEMON) -v

## Все тесты с -race
test-race:
	$(GO) test -race ./...
