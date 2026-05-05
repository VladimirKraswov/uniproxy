#!/bin/bash

# Универсальный скрипт переключения прокси (macOS / Linux)
# Использование: ./toggle_proxy.sh [on|off]

PROXY_HOST="192.168.31.3:8080"
PROXY_URL="http://${PROXY_HOST}"

# Определяем ОС
if [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macos"
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="linux"
else
    echo "Неизвестная ОС: $OSTYPE"
    exit 1
fi

# Функция для sudo (если доступен)
maybe_sudo() {
    if [ "$OS" = "macos" ] || [ "$EUID" -ne 0 ] 2>/dev/null; then
        sudo "$@"
    else
        "$@"
    fi
}

# Функция включения прокси
enable_proxy() {
    echo "🔄 Переключаем на прокси (${PROXY_URL})..."

    # pip (работает одинаково)
    mkdir -p ~/.config/pip 2>/dev/null
    cat > ~/.config/pip/pip.conf << EOF
[global]
index-url = ${PROXY_URL}/pypi/simple/
trusted-host = ${PROXY_HOST}
EOF
    echo "  ✓ pip настроен"

    # apt (только Linux)
    if [ "$OS" = "linux" ]; then
        echo "Acquire::http::Proxy \"${PROXY_URL}/apt/\";" | maybe_sudo tee /etc/apt/apt.conf.d/00proxy > /dev/null
        echo "  ✓ apt настроен"
    else
        echo "  - apt: не требуется на macOS"
    fi

    # Homebrew (macOS)
    if [ "$OS" = "macos" ] && command -v brew &> /dev/null; then
        export HOMEBREW_ARTIFACT_DOMAIN="${PROXY_URL}"
        echo "  ✓ Homebrew настроен (для текущей сессии)"
    fi

    # Docker
    if command -v docker &> /dev/null; then
        DOCKER_CONFIG=""
        if [ "$OS" = "macos" ]; then
            DOCKER_CONFIG="$HOME/.docker/daemon.json"
        else
            DOCKER_CONFIG="/etc/docker/daemon.json"
        fi

        # Создаём директорию, если нужно
        maybe_sudo mkdir -p "$(dirname "$DOCKER_CONFIG")" 2>/dev/null

        echo '{"registry-mirrors":["'"${PROXY_URL}"'"]}' | maybe_sudo tee "$DOCKER_CONFIG" > /dev/null

        # Перезапуск Docker
        if [ "$OS" = "macos" ]; then
            echo "  ⚠ Docker Desktop нужно перезапустить вручную"
        else
            maybe_sudo systemctl restart docker 2>/dev/null && echo "  ✓ Docker перезапущен" || echo "  ⚠ Docker: не удалось перезапустить"
        fi
    fi

    # npm
    if command -v npm &> /dev/null; then
        npm config set registry "${PROXY_URL}/npm/" 2>/dev/null
        echo "  ✓ npm настроен"
    fi

    # Hugging Face
    export HF_ENDPOINT="${PROXY_URL}/hf"
    echo "  ✓ HF_ENDPOINT установлен для текущей сессии"

    echo ""
    echo "✅ Прокси включён (${OS})"
}

# Функция отключения прокси
disable_proxy() {
    echo "🔄 Переключаем на прямые репозитории..."

    # pip
    mkdir -p ~/.config/pip 2>/dev/null
    cat > ~/.config/pip/pip.conf << EOF
[global]
index-url = https://pypi.org/simple/
EOF
    echo "  ✓ pip настроен на pypi.org"

    # apt
    if [ "$OS" = "linux" ]; then
        maybe_sudo rm -f /etc/apt/apt.conf.d/00proxy
        echo "  ✓ apt: прокси удалён"
    fi

    # Homebrew (macOS)
    if [ "$OS" = "macos" ]; then
        unset HOMEBREW_ARTIFACT_DOMAIN
        echo "  ✓ Homebrew: прокси удалён для текущей сессии"
    fi

    # Docker
    if command -v docker &> /dev/null; then
        DOCKER_CONFIG=""
        if [ "$OS" = "macos" ]; then
            DOCKER_CONFIG="$HOME/.docker/daemon.json"
        else
            DOCKER_CONFIG="/etc/docker/daemon.json"
        fi

        echo '{}' | maybe_sudo tee "$DOCKER_CONFIG" > /dev/null

        if [ "$OS" = "linux" ]; then
            maybe_sudo systemctl restart docker 2>/dev/null
        fi
        echo "  ✓ Docker настроен на прямые репозитории"
    fi

    # npm
    if command -v npm &> /dev/null; then
        npm config delete registry 2>/dev/null
        echo "  ✓ npm: прокси удалён"
    fi

    # Hugging Face
    unset HF_ENDPOINT
    echo "  ✓ HF_ENDPOINT сброшен"

    echo ""
    echo "✅ Прямые репозитории включены (${OS})"
}

# Проверка доступности прокси
check_proxy() {
    if curl -s --max-time 2 --connect-timeout 2 "${PROXY_URL}/__cache__/ping" 2>/dev/null | grep -q "pong"; then
        return 0
    else
        return 1
    fi
}

# Главная логика
case "${1}" in
    on)
        enable_proxy
        ;;
    off)
        disable_proxy
        ;;
    *)
        echo "⚙️  Определена ОС: ${OS}"
        echo "Проверка прокси (${PROXY_URL})..."
        if check_proxy; then
            echo "✅ Прокси доступен"
            echo ""
            echo "Выберите действие:"
            echo "  1) Включить прокси"
            echo "  2) Оставить как есть"
            read -p "Ваш выбор (1/2): " choice
            if [ "$choice" = "1" ]; then
                enable_proxy
            fi
        else
            echo "❌ Прокси недоступен"
            echo ""
            echo "Выберите действие:"
            echo "  1) Переключить на прямые репозитории"
            echo "  2) Оставить как есть"
            read -p "Ваш выбор (1/2): " choice
            if [ "$choice" = "1" ]; then
                disable_proxy
            fi
        fi
        ;;
esac

# Показываем текущий статус
echo ""
echo "========================================="
echo "  Текущий статус (${OS})"
echo "========================================="

# pip
PIP_URL=$(pip config get global.index-url 2>/dev/null || echo "не настроен")
echo "pip:  ${PIP_URL}"

# npm
if command -v npm &> /dev/null; then
    NPM_REG=$(npm config get registry 2>/dev/null || echo "по умолчанию")
    echo "npm:  ${NPM_REG}"
fi

# Hugging Face
echo "HF:   ${HF_ENDPOINT:-по умолчанию}"

# apt (только Linux)
if [ "$OS" = "linux" ]; then
    if [ -f /etc/apt/apt.conf.d/00proxy ]; then
        echo "apt:  $(cat /etc/apt/apt.conf.d/00proxy)"
    else
        echo "apt:  прямой доступ"
    fi
fi

# Homebrew (только macOS)
if [ "$OS" = "macos" ]; then
    echo "brew: ${HOMEBREW_ARTIFACT_DOMAIN:-прямой доступ}"
fi

# Docker
echo ""
echo "💡 Совет: для постоянного HF_ENDPOINT добавьте в ~/.bashrc или ~/.zshrc:"
echo "   export HF_ENDPOINT=${PROXY_URL}/hf"