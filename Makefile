.PHONY: build clean dev webui-build

# Сборка всего проекта
build: webui-build
	go build -o uniproxy main.go

# Сборка только Web UI
webui-build:
	mkdir -p webui/dist
	touch webui/dist/index.html

# Очистка
clean:
	rm -f uniproxy
	rm -rf webui/dist

# Запуск в режиме разработки (фронтенд с прокси)
dev:
	go run main.go

# Запуск бэкенда (для тестов)
run:
	go run main.go
