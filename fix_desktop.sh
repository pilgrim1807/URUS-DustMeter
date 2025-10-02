#!/bin/bash
set -e

APP_NAME="urus-dustmeter"
DESKTOP_FILE="assets/${APP_NAME}.desktop"
ICON_SRC="assets/icons/icon-512.png"

# Пути назначения
DEB_DIR="deb/usr/share"
APPIMAGE_DIR="appimage/URUS-DustMeter.AppDir/usr/share"

echo "🔧 Копирую .desktop и иконки..."

# Для DEB
install -Dm644 "$DESKTOP_FILE" "$DEB_DIR/applications/${APP_NAME}.desktop"
install -Dm644 "$ICON_SRC" "$DEB_DIR/icons/hicolor/256x256/apps/${APP_NAME}.png"

# Для AppImage
install -Dm644 "$DESKTOP_FILE" "$APPIMAGE_DIR/applications/${APP_NAME}.desktop"
install -Dm644 "$ICON_SRC" "$APPIMAGE_DIR/icons/hicolor/512x512/apps/${APP_NAME}.png"

# Для локальной системы (только для теста!)
LOCAL_DESKTOP="$HOME/.local/share/applications/${APP_NAME}.desktop"
LOCAL_ICON="$HOME/.local/share/icons/hicolor/512x512/apps/${APP_NAME}.png"

install -Dm644 "$DESKTOP_FILE" "$LOCAL_DESKTOP"
install -Dm644 "$ICON_SRC" "$LOCAL_ICON"

echo "✅ Файлы установлены"

# Обновляем кэш иконок и меню (Linux Desktop Environments)
if command -v update-desktop-database >/dev/null; then
    update-desktop-database ~/.local/share/applications || true
fi

if command -v gtk-update-icon-cache >/dev/null; then
    gtk-update-icon-cache -f -t ~/.local/share/icons/hicolor || true
fi

echo "🎉 Готово! Теперь 'URUS DustMeter' появится в меню приложений."

