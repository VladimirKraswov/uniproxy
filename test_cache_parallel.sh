#!/bin/bash

# Use localhost for testing unless specified
PROXY_HOST=${PROXY_HOST:-"localhost"}
PROXY_PORT=${PROXY_PORT:-"8080"}
PROXY="http://${PROXY_HOST}:${PROXY_PORT}"
BASE_PATH="/__cache__"
CACHE_API="${PROXY}${BASE_PATH}"

TMPDIR=$(mktemp -d)
cd $TMPDIR

PASS=0
FAIL=0
RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

pass() { echo -e "${GREEN}[PASS]${NC} $1"; PASS=$((PASS+1)); }
fail() { echo -e "${RED}[FAIL]${NC} $1"; FAIL=$((FAIL+1)); }

echo "========================================="
echo "  Тесты универсального кеширующего прокси"
echo "========================================="
echo

# --------------------------------------------------
echo "--- 1. API: ping ---"
PONG=$(curl -s "${CACHE_API}/ping")
if [ "$PONG" = "pong" ]; then
    pass "ping вернул pong"
else
    fail "ping: ожидалось 'pong', получено '$PONG'"
fi
echo

# --------------------------------------------------
echo "--- 2. API: очистка кеша ---"
CLEAR=$(curl -s -X POST "${CACHE_API}/api/clear")
if echo "$CLEAR" | grep -q '"status":"ok"'; then
    pass "clear отработал: $CLEAR"
else
    fail "clear: ответ не содержит status:ok: $CLEAR"
fi
echo

# --------------------------------------------------
echo "--- 3. API: stats после очистки ---"
STATS=$(curl -s "${CACHE_API}/api/stats")
if echo "$STATS" | grep -q '"file_count":0'; then
    pass "stats: file_count=0"
else
    fail "stats: ожидалось file_count=0, получено: $STATS"
fi
# Check uptime_sec
if echo "$STATS" | grep -q '"uptime_sec":'; then
    pass "stats: contains uptime_sec"
else
    fail "stats: missing uptime_sec"
fi
echo

# --------------------------------------------------
echo "--- 4. Параллельная загрузка (curl) ---"
# We don't want to rely on python/pip in the sandbox if not necessary,
# especially since we need to mock or use a real upstream.
# Let's use a known URL that our proxy can reach if internet is available.
# Otherwise, we might need a local test server.
URL="${PROXY}/pypi/static/images/logo.svg"
for i in {1..5}; do
    curl -s -o /dev/null "$URL" &
done
wait
pass "Параллельные запросы завершены"
echo

# --------------------------------------------------
echo "--- 5. Проверка отсутствия дублей в кеше ---"
FILE_COUNT=$(curl -s "${CACHE_API}/api/stats" | grep -o '"file_count":[0-9]*' | cut -d: -f2)
if [ "$FILE_COUNT" -eq 1 ]; then
    pass "В кеше ровно 1 файл (count=$FILE_COUNT), дубли не созданы"
else
    fail "В кеше ожидался 1 файл, получено: $FILE_COUNT"
fi
echo

# --------------------------------------------------
echo "--- 6. X-Cache: MISS -> HIT ---"
curl -s -X POST "${CACHE_API}/api/clear" > /dev/null
URL="${PROXY}/pypi/static/images/logo.svg"

TMPHEAD=$(mktemp)
curl -s -D "$TMPHEAD" -o /dev/null "$URL"
FIRST=$(grep -i "^X-Cache:" "$TMPHEAD" | tr -d '\r')
rm "$TMPHEAD"

TMPHEAD=$(mktemp)
curl -s -D "$TMPHEAD" -o /dev/null "$URL"
SECOND=$(grep -i "^X-Cache:" "$TMPHEAD" | tr -d '\r')
rm "$TMPHEAD"

if echo "$FIRST" | grep -q "MISS"; then
    pass "Первый запрос: X-Cache: MISS"
else
    fail "Первый запрос: ожидался MISS, получено '$FIRST'"
fi

if echo "$SECOND" | grep -q "HIT"; then
    pass "Второй запрос: X-Cache: HIT"
else
    fail "Второй запрос: ожидался HIT, получено '$SECOND'"
fi
echo

# --------------------------------------------------
echo "--- 7. API: list with filter ---"
LIST=$(curl -s "${CACHE_API}/api/files")
if echo "$LIST" | grep -q '\[{'; then
    pass "list вернул массив объектов"
else
    fail "list: ожидался JSON-массив объектов"
fi
echo

# --------------------------------------------------
echo "--- 8. API: delete по хэшу ---"
HASH=$(echo "$LIST" | grep -o '"hash":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$HASH" ]; then
    DELRESP=$(curl -s -X DELETE "${CACHE_API}/api/files/${HASH}")
    if echo "$DELRESP" | grep -q '"status":"ok"'; then
        pass "Удалён файл по хэшу $HASH"
    else
        fail "delete по хэшу не удался: $DELRESP"
    fi
else
    fail "Нет файлов для удаления"
fi
echo

# --------------------------------------------------
echo "--- 9. API: CORS test ---"
CORS=$(curl -s -I -X OPTIONS "${CACHE_API}/api/stats")
if echo "$CORS" | grep -q "Access-Control-Allow-Origin: \*"; then
    pass "CORS заголовки присутствуют"
else
    fail "CORS заголовки отсутствуют"
fi
echo

# --------------------------------------------------
echo "--- 10. Redirect test ---"
REDIR=$(curl -s -I "${CACHE_API}/")
if echo "$REDIR" | grep -q "301 Moved Permanently" && echo "$REDIR" | grep -q "Location: ${BASE_PATH}/ui/"; then
    pass "Редирект на UI работает"
else
    fail "Редирект на UI не работает: $REDIR"
fi
echo

# --------------------------------------------------
echo "--- 11. Disks API ---"
DISKS=$(curl -s "${CACHE_API}/api/disks")
if echo "$DISKS" | grep -q '"total":' && echo "$DISKS" | grep -q '"free":'; then
    pass "Disks API вернул данные"
else
    fail "Disks API ошибка: $DISKS"
fi
echo

# --------------------------------------------------
echo "--- 12. Non-existent upstream ---"
CODE=$(curl -s -o /dev/null -w "%{http_code}" "${PROXY}/invalid-path/")
if [ "$CODE" -eq 502 ]; then
    pass "Несуществующий upstream вернул 502"
else
    fail "Ожидался 502, получено $CODE"
fi
echo

# --------------------------------------------------
echo "========================================="
echo -e "Результаты: ${GREEN}${PASS} passed${NC}, ${RED}${FAIL} failed${NC}"
echo "========================================="

rm -rf $TMPDIR

if [ $FAIL -ne 0 ]; then
    exit 1
fi
exit 0
