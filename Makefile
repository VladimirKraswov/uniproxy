.PHONY: build clean dev webui-build deploy

TARGET_IP ?= 192.168.31.3
TARGET_USER ?= root
TARGET_BIN_DIR = /usr/local/bin
TARGET_CONF_DIR = /etc/uniproxy
TARGET_WORK_DIR = /opt/uniproxy

# Сборка всего проекта
build: webui-build
	go build -o uniproxy main.go

# Сборка только Web UI (заглушка для компиляции)
webui-build:
	mkdir -p webui/dist
	touch webui/dist/index.html

# Очистка
clean:
	rm -f uniproxy
	rm -rf webui/dist

# Запуск в режиме разработки
dev:
	go run main.go

# Запуск бэкенда
run:
	go run main.go

# Полный деплой одной командой
deploy: build
	ssh $(TARGET_USER)@$(TARGET_IP) "mkdir -p $(TARGET_CONF_DIR) $(TARGET_WORK_DIR) /var/cache/uniproxy"
	scp uniproxy $(TARGET_USER)@$(TARGET_IP):$(TARGET_BIN_DIR)/uniproxy
	scp config.json $(TARGET_USER)@$(TARGET_IP):$(TARGET_CONF_DIR)/config.json
	scp uniproxy.service $(TARGET_USER)@$(TARGET_IP):/etc/systemd/system/uniproxy.service
	ssh $(TARGET_USER)@$(TARGET_IP) "systemctl daemon-reload && systemctl enable uniproxy && systemctl restart uniproxy"

# Установка (старый вариант для совместимости)
install: deploy
