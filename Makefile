TARGET_IP ?=

.PHONY: build webui-build test deploy clean run dev

build: webui-build
	go build -o uniproxy main.go

webui-build:
	cd webui && npm install && npm run build

test:
	go test ./... -v -race
	./test_cache_parallel.sh

deploy:
	@if [ -z "$(TARGET_IP)" ]; then \
		echo "TARGET_IP is not set. Usage: make deploy TARGET_IP=192.168.x.x"; \
		exit 1; \
	fi
	ssh root@$(TARGET_IP) "id -u uniproxy >/dev/null 2>&1 || useradd -r -s /bin/false uniproxy"
	ssh root@$(TARGET_IP) "mkdir -p /opt/uniproxy /var/cache/uniproxy /etc/uniproxy"
	ssh root@$(TARGET_IP) "chown uniproxy:uniproxy /var/cache/uniproxy /opt/uniproxy /etc/uniproxy"
	scp uniproxy root@$(TARGET_IP):/usr/local/bin/uniproxy
	scp config.json root@$(TARGET_IP):/etc/uniproxy/config.json
	scp uniproxy.service root@$(TARGET_IP):/etc/systemd/system/uniproxy.service
	ssh root@$(TARGET_IP) "systemctl daemon-reload && systemctl enable uniproxy && systemctl restart uniproxy"

clean:
	rm -f uniproxy
	rm -rf webui/dist

run: build
	./uniproxy -config config.json

dev:
	go run main.go -config config.json
