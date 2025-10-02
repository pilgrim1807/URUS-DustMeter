#!/usr/bin/env bash
set -e

ROOT="$(pwd)"

echo "🚀 Пересортировка проекта в $ROOT"

# === 1. Создаём новые папки ===
mkdir -p cmd assets assets/icons packaging/linux packaging/windows packaging/macos dist build

# === 2. Go код ===
mv -v main.go serial*.go detect_default_port_*.go webui.go ui_*.go mock*.go "$ROOT/cmd/" 2>/dev/null || true

# === 3. Общие ресурсы ===
mv -v assets/css assets/js assets/img assets/index.html assets/manifest.json \
assets/offline.html assets/browserconfig.xml assets/*.desktop \
assets/*.xml "$ROOT/assets/" 2>/dev/null || true

# === 4. Иконки ===
mv -v assets/icons/icon-*.png assets/icons/icon.png "$ROOT/assets/icons/" 2>/dev/null || true
mv -v assets/icons/icon.ico "$ROOT/assets/icons/" 2>/dev/null || true
mv -v assets/icons/icon.icns "$ROOT/assets/icons/" 2>/dev/null || true

# === 5. Linux ===
mv -v deb appimage "$ROOT/packaging/linux/" 2>/dev/null || true
mv -v uruspmui.service "$ROOT/packaging/linux/" 2>/dev/null || true

# === 6. Windows ===
mv -v win/*.nsi win/*.rc win/*.syso win/*.ico win/*.bmp "$ROOT/packaging/windows/" 2>/dev/null || true

# === 7. macOS ===
mv -v Info.plist icon.icns icon.iconset "$ROOT/packaging/macos/" 2>/dev/null || true

# === 8. Сборка (Makefile, build.sh, Dockerfile) ===
mv -v Makefile build.sh Dockerfile "$ROOT/build/" 2>/dev/null || true

# === 9. Дистрибутивы ===
mv -v *.deb *.AppImage *.exe *.dmg "$ROOT/dist/" 2>/dev/null || true

echo "✅ Проект пересортирован!"
