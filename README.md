```markdown
# UniProxy — Универсальный кеширующий прокси для разработки

Локальный прокси-сервер для кеширования пакетов из PyPI, APT, Docker Hub, npm, Hugging Face и NVIDIA CUDA.
Позволяет экономить внешний трафик и ускоряет установку зависимостей при повторных запросах.

## Содержание

- [Архитектура и размещение](#архитектура-и-размещение)
- [Установка и настройка сервера](#установка-и-настройка-сервера)
- [Конфигурация](#конфигурация)
- [Управление сервисом](#управление-сервисом)
- [API управления кешем](#api-управления-кешем)
- [Настройка клиентов](#настройка-клиентов)
- [Тестирование](#тестирование)
- [Обслуживание](#обслуживание)
- [Диагностика проблем](#диагностика-проблем)
- [План развития](#план-развития)

---

## Архитектура и размещение

### Где развёрнут

| Компонент       | Адрес / Расположение                        |
|-----------------|---------------------------------------------|
| Хост            | Proxmox VE, узел `pve`                      |
| Контейнер       | LXC CT9003, hostname `cache-proxy`          |
| IP контейнера   | `192.168.31.3`                              |
| Порт прокси     | `8080`                                      |
| ОС контейнера   | Debian 12 (Bookworm), минимальная установка |

### Файловая структура внутри контейнера

```
/opt/uniproxy/               # Рабочая директория проекта
├── main.go                  # Исходный код прокси на Go
├── config.json              # Конфигурация upstream и кеша
├── uniproxy                 # Скомпилированный бинарник (рабочий)
├── test_cache_parallel.sh   # Скрипт тестирования

/usr/local/bin/uniproxy      # Установленный бинарник (системный)

/etc/uniproxy.json           # Альтернативное размещение конфига (не используется)
/etc/systemd/system/uniproxy.service  # Systemd-юнит

/var/cache/uniproxy/         # Директория кеша
└── <sha256-hash>.http       # Закешированные HTTP-ответы
```

### Сетевая схема

```
Клиенты (192.168.31.x)  →  :8080  →  UniProxy  →  Интернет
                                ↓
                          /var/cache/uniproxy (диск)
```

---

## Установка и настройка сервера

### Первичная установка (с нуля)

1. **Создать LXC-контейнер в Proxmox**
   - ID: `9003` (или любой)
   - ОС: Debian 12 (Bookworm)
   - Диск: 4-8 ГБ (системный)
   - Сеть: статический IP `192.168.31.3/24`, шлюз `192.168.31.200`
   - DNS: `8.8.8.8` (если локальный DNS не работает)

2. **Установить Go** (внутри контейнера)
   ```bash
   apt update && apt install -y wget
   wget https://go.dev/dl/go1.22.10.linux-amd64.tar.gz
   tar -C /usr/local -xzf go1.22.10.linux-amd64.tar.gz
   echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
   source /etc/profile
   ```

3. **Скопировать исходники**
   ```bash
   mkdir -p /opt/uniproxy
   # Скопировать main.go и config.json через scp
   ```

4. **Собрать и установить**
   ```bash
   cd /opt/uniproxy
   go build -o uniproxy main.go
   mv uniproxy /usr/local/bin/
   mkdir -p /var/cache/uniproxy
   ```

5. **Создать systemd-сервис**
   ```bash
   cat > /etc/systemd/system/uniproxy.service << 'EOF'
   [Unit]
   Description=Universal Cache Proxy
   After=network.target

   [Service]
   ExecStart=/usr/local/bin/uniproxy /opt/uniproxy/config.json
   Restart=always
   User=root

   [Install]
   WantedBy=multi-user.target
   EOF

   systemctl daemon-reload
   systemctl enable --now uniproxy
   ```

### Обновление существующей установки

```bash
# Скопировать новый main.go
scp main.go root@192.168.31.3:/opt/uniproxy/

# Пересобрать и перезапустить
ssh root@192.168.31.3 << 'ENDSSH'
cd /opt/uniproxy
/usr/local/go/bin/go build -o /usr/local/bin/uniproxy main.go
systemctl restart uniproxy
ENDSSH
```

---

## Конфигурация

### config.json

```json
{
  "listen": ":8080",
  "cache_dir": "/var/cache/uniproxy",
  "upstreams": [
    {
      "prefix": "/pypi/",
      "target": "https://pypi.org/",
      "cache_ttl": 0
    },
    {
      "prefix": "/apt/",
      "target": "http://archive.ubuntu.com/ubuntu/",
      "cache_ttl": 3600
    },
    {
      "prefix": "/docker/",
      "target": "https://registry-1.docker.io/",
      "cache_ttl": 0
    },
    {
      "prefix": "/npm/",
      "target": "https://registry.npmjs.org/",
      "cache_ttl": 600
    },
    {
      "prefix": "/hf/",
      "target": "https://huggingface.co/",
      "cache_ttl": 0
    },
    {
      "prefix": "/cuda/",
      "target": "https://developer.download.nvidia.com/compute/cuda/repos/",
      "cache_ttl": 0
    }
  ]
}
```

### Параметры

| Поле       | Описание                                                       |
|------------|----------------------------------------------------------------|
| `listen`   | Адрес и порт, на которых слушает прокси                        |
| `cache_dir`| Путь к директории кеша на диске                                |
| `prefix`   | URL-префикс, по которому прокси определяет upstream            |
| `target`   | URL удалённого реестра                                         |
| `cache_ttl`| Время жизни кеша в секундах (`0` = вечный кеш)                 |

### Рекомендации по TTL

| Upstream   | TTL       | Причина                                                |
|------------|-----------|--------------------------------------------------------|
| `/pypi/`   | `0`       | Wheel-файлы иммутабельны, индексы обновляются редко    |
| `/apt/`    | `3600`    | Индексы пакетов обновляются, .deb — вечные             |
| `/docker/` | `0`       | Блобы (слои) и манифесты по digest — иммутабельны      |
| `/npm/`    | `600`     | Метаданные пакетов меняются, tarball — вечные          |
| `/hf/`     | `0`       | Файлы моделей и датасетов неизменяемы                  |
| `/cuda/`   | `0`       | Установочные файлы и драйверы версионированы           |

---

## Управление сервисом

### Основные команды

```bash
# Статус сервиса
systemctl status uniproxy

# Перезапуск
systemctl restart uniproxy

# Просмотр логов (если есть journalctl)
journalctl -u uniproxy -f

# Просмотр логов (альтернативный)
tail -f /var/log/syslog | grep uniproxy
```

### Остановка и запуск

```bash
systemctl stop uniproxy      # Остановить
systemctl start uniproxy     # Запустить
systemctl disable uniproxy   # Убрать из автозагрузки
```

---

## API управления кешем

Базовый URL: `http://192.168.31.3:8080/__cache__`

| Метод | Эндпоинт                 | Описание                                | Пример                                |
|-------|--------------------------|-----------------------------------------|---------------------------------------|
| GET   | `/__cache__/ping`        | Проверка живости                        | `curl http://.../__cache__/ping`      |
| GET   | `/__cache__/stats`       | Статистика кеша (файлы, размер)         | `curl http://.../__cache__/stats`     |
| GET   | `/__cache__/list`        | Список всех файлов в кеше               | `curl http://.../__cache__/list`      |
| POST  | `/__cache__/clear`       | Полная очистка кеша                     | `curl -X POST http://.../clear`       |
| POST  | `/__cache__/delete?file=`| Удаление конкретного файла              | `curl -X POST "http://.../delete?file=abc.http"` |

### Примеры ответов

**`/stats`:**
```json
{
  "cache_dir": "/var/cache/uniproxy",
  "file_count": 15,
  "total_size": 125829120
}
```

**`/list`:**
```json
[
  {
    "name": "abc123.http",
    "size": 39218
  },
  {
    "name": "def456.http",
    "size": 125232
  }
]
```

**`/clear`:**
```json
{"status":"ok","deleted":15}
```

**`/delete?file=abc123.http`:**
```json
{"status":"ok","deleted":"abc123.http"}
```

### Заголовки ответов

| Заголовок  | Значение       | Описание                        |
|------------|----------------|---------------------------------|
| `X-Cache`  | `HIT` / `MISS` | Был ли ответ отдан из кеша      |

---

## Настройка клиентов

### pip (Python)

```bash
# Настройка
pip config set global.index-url http://192.168.31.3:8080/pypi/simple/
pip config set global.trusted-host 192.168.31.3

# Проверка
pip config get global.index-url
```

### APT (Debian/Ubuntu)

```bash
# Настройка
echo 'Acquire::http::Proxy "http://192.168.31.3:8080/apt/";' | sudo tee /etc/apt/apt.conf.d/00proxy

# Проверка
cat /etc/apt/apt.conf.d/00proxy
```

### Docker

```bash
# Настройка
sudo tee /etc/docker/daemon.json << 'EOF'
{
  "registry-mirrors": ["http://192.168.31.3:8080"]
}
EOF

# Применить
sudo systemctl restart docker

# Проверка
docker info | grep -A5 "Registry Mirrors"
```

### npm (Node.js)

```bash
# Настройка
npm config set registry http://192.168.31.3:8080/npm/

# Проверка
npm config get registry
```

### Hugging Face

```bash
# Настройка (на постоянной основе — добавить в ~/.bashrc)
export HF_ENDPOINT=http://192.168.31.3:8080/hf

# Проверка
echo $HF_ENDPOINT
```

### NVIDIA CUDA

```bash
# Через APT (как обычный APT-репозиторий)
# Дополнительных настроек не требуется, если APT уже настроен

# Для прямых загрузок:
export NVIDIA_DOWNLOAD_PROXY=http://192.168.31.3:8080/cuda/
```

---

## Тестирование

### Быстрая проверка работоспособности

```bash
# Проверка живости
curl http://192.168.31.3:8080/__cache__/ping
# Ожидаемый ответ: pong

# Проверка кеширования индекса PyPI
curl -s -X POST http://192.168.31.3:8080/__cache__/clear
curl -s -i http://192.168.31.3:8080/pypi/simple/tqdm/ | grep X-Cache
# Первый запрос: X-Cache: MISS
curl -s -i http://192.168.31.3:8080/pypi/simple/tqdm/ | grep X-Cache
# Второй запрос: X-Cache: HIT
```

### Полный тестовый скрипт

```bash
bash test_cache_parallel.sh
```

Скрипт проверяет:
- API управления кешем (ping, stats, list, clear, delete)
- Параллельную загрузку пакетов (без дублирования)
- Корректность заголовков X-Cache (MISS → HIT)
- Установку Python-пакетов через прокси

### Ручная проверка кеша

```bash
# Войти в контейнер
ssh root@192.168.31.3

# Посмотреть файлы кеша
ls -la /var/cache/uniproxy/

# Посмотреть статистику
curl http://127.0.0.1:8080/__cache__/stats
```

---

## Обслуживание

### Очистка кеша

```bash
# Полная очистка
curl -X POST http://192.168.31.3:8080/__cache__/clear

# Удаление файлов старше 30 дней (внутри контейнера)
find /var/cache/uniproxy -name "*.http" -mtime +30 -delete
```

### Мониторинг размера кеша

```bash
# Через API
curl -s http://192.168.31.3:8080/__cache__/stats | jq .

# Напрямую
du -sh /var/cache/uniproxy/
```

### Перенос кеша на отдельный диск

1. Подключить новый диск в Proxmox к контейнеру (например, в `/mnt/cache`)
2. Остановить сервис: `systemctl stop uniproxy`
3. Перенести данные: `mv /var/cache/uniproxy/* /mnt/cache/uniproxy/`
4. Изменить `cache_dir` в `/opt/uniproxy/config.json` на `/mnt/cache/uniproxy`
5. Запустить сервис: `systemctl start uniproxy`

### Автозапуск после перезагрузки хоста

Контейнер LXC в Proxmox можно настроить на автозапуск:
- В веб-интерфейсе: выберите контейнер → Options → Start at boot → Yes.

Сервис `uniproxy` внутри контейнера уже добавлен в автозагрузку (`systemctl enable`).

---

## Диагностика проблем

### Прокси не отвечает

```bash
# Проверить, запущен ли сервис
systemctl status uniproxy

# Проверить, слушает ли порт
ss -tlnp | grep 8080

# Проверить логи
journalctl -u uniproxy -n 50 --no-pager
```

### Кеш не сохраняется

- Проверить права на `/var/cache/uniproxy` (`drwxr-xr-x`, владелец root)
- Проверить свободное место: `df -h /var/cache/uniproxy`
- Проверить логи на ошибки записи

### Клиент не может подключиться

- Проверить сетевую доступность: `ping 192.168.31.3`
- Проверить, что порт открыт: `curl http://192.168.31.3:8080/__cache__/ping`
- Проверить настройки файервола (на хосте Proxmox и в контейнере)

### DNS не работает в контейнере

```bash
# Проверить текущий DNS
cat /etc/resolv.conf

# Установить вручную
echo "nameserver 8.8.8.8" > /etc/resolv.conf

# Закрепить (чтобы не сбрасывался)
echo 'make_resolv_conf() { :; }' >> /etc/dhcp/dhclient-enter-hooks.d/nodnsupdate
chmod +x /etc/dhcp/dhclient-enter-hooks.d/nodnsupdate
```

### Параллельная установка дублирует файлы

Убедитесь, что используется последняя версия `main.go` с блокировками (`lockMap`). Проверьте логи:
```
served from cache (after lock)
```
Если такой записи нет, блокировки не работают. Обновите код.

---

## Быстрое переключение клиента (прокси ↔ прямой доступ)

Скрипт `toggle_proxy.sh` (на клиентской машине):

```bash
# Включить прокси
./toggle_proxy.sh on

# Отключить (прямые репозитории)
./toggle_proxy.sh off

# Автоматическое определение (проверяет доступность)
./toggle_proxy.sh
```

Скрипт поддерживает macOS и Linux, настраивает pip, apt, Docker, npm, Homebrew, Hugging Face.

---

## План развития

- [ ] Веб-интерфейс для просмотра статистики и управления кешем
- [ ] Автоочистка кеша по размеру (LRU)
- [ ] Prometheus-метрики для мониторинга
- [ ] HTTPS на входе (свой сертификат)
- [ ] Аутентификация для доступа к прокси
- [ ] Поддержка Kubernetes (Helm-чарт)
- [ ] Автоматический сбор метрик hit/miss ratio
- [ ] Кеширование ответов с Range-заголовками (докачка)

---

## Контакты и поддержка

При возникновении проблем или предложений по улучшению:
1. Проверить логи: `ssh root@192.168.31.3 'systemctl status uniproxy'`
2. Проверить API: `curl http://192.168.31.3:8080/__cache__/ping`
3. Описать проблему с приложением вывода команд

---

**Версия:** 1.0  
**Дата:** 2026-05-05  
**Go:** 1.22.10  
**ОС контейнера:** Debian 12 (Bookworm)  
**Платформа:** Proxmox VE (LXC)