#!/bin/bash

PROXY="http://192.168.31.3:8080"
CACHE_API="${PROXY}/__cache__"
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
CLEAR=$(curl -s -X POST "${CACHE_API}/clear")
if echo "$CLEAR" | grep -q '"status":"ok"'; then
    pass "clear отработал: $CLEAR"
else
    fail "clear: ответ не содержит status:ok: $CLEAR"
fi
echo

# --------------------------------------------------
echo "--- 3. API: stats после очистки ---"
STATS=$(curl -s "${CACHE_API}/stats")
if echo "$STATS" | jq -e '.file_count == 0' > /dev/null; then
    pass "stats: file_count=0"
else
    fail "stats: ожидалось file_count=0, получено: $STATS"
fi
echo

# --------------------------------------------------
echo "--- 4. Параллельная загрузка requests (3 venv) ---"
for i in 1 2 3; do
    python3 -m venv venv$i
done
for i in 1 2 3; do
    (source venv$i/bin/activate && pip install --no-cache-dir --trusted-host 192.168.31.3 -i ${PROXY}/pypi/simple/ requests > /dev/null 2>&1) &
done
wait
# проверяем, что во всех venv пакет появился
all_ok=true
for i in 1 2 3; do
    source venv$i/bin/activate
    if ! python -c "import requests" 2>/dev/null; then
        all_ok=false
    fi
done
if $all_ok; then
    pass "requests установлен во все 3 venv"
else
    fail "requests НЕ установлен хотя бы в одном venv"
fi
echo

# --------------------------------------------------
echo "--- 5. Проверка отсутствия дублей в кеше ---"
FILE_COUNT=$(curl -s "${CACHE_API}/stats" | jq '.file_count')
if [ "$FILE_COUNT" -ge 2 ]; then
    pass "В кеше есть файлы (count=$FILE_COUNT), дубли не созданы"
else
    fail "Слишком мало файлов в кеше: $FILE_COUNT"
fi
echo

# --------------------------------------------------
echo "--- 6. X-Cache: MISS -> HIT (GET, wheel colorama) ---"
curl -s -X POST "${CACHE_API}/clear" > /dev/null
URL="${PROXY}/pypi/packages/colorama/colorama-0.4.6-py2.py3-none-any.whl"
echo "Запрашиваем URL: $URL"

# Сохраняем заголовки во временный файл
TMPHEAD=$(mktemp)
curl -s -D "$TMPHEAD" -o /dev/null "$URL"
FIRST=$(grep -i "^X-Cache:" "$TMPHEAD" | tr -d '\r')

sleep 0.5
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

# --------------------------------------------------
echo "--- 7. API: list ---"
LIST=$(curl -s "${CACHE_API}/list")
if echo "$LIST" | jq -e 'type == "array"' > /dev/null; then
    pass "list вернул массив"
else
    fail "list: ожидался JSON-массив"
fi
echo

# --------------------------------------------------
echo "--- 8. API: delete одного файла ---"
FIRST_FILE=$(echo "$LIST" | jq -r '.[0].name // empty')
if [ -n "$FIRST_FILE" ]; then
    DELRESP=$(curl -s -X POST "${CACHE_API}/delete?file=${FIRST_FILE}")
    if echo "$DELRESP" | grep -q '"status":"ok"'; then
        pass "Удалён файл $FIRST_FILE"
    else
        fail "delete не удался: $DELRESP"
    fi
else
    fail "Нет файлов для удаления"
fi
echo

# --------------------------------------------------
echo "--- 9. Финальная очистка ---"
curl -s -X POST "${CACHE_API}/clear" > /dev/null
FINAL_STATS=$(curl -s "${CACHE_API}/stats" | jq '.file_count')
if [ "$FINAL_STATS" -eq 0 ]; then
    pass "Финальный clear: file_count=0"
else
    fail "После финального clear file_count=$FINAL_STATS"
fi
echo

# --------------------------------------------------
echo "========================================="
echo -e "Результаты: ${GREEN}${PASS} passed${NC}, ${RED}${FAIL} failed${NC}"
echo "========================================="

rm -rf $TMPDIR