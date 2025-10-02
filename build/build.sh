#!/usr/bin/env bash
set -e

APP_NAME="urus-dustmeter"
ROOT_DIR="$(pwd)"
DIST_DIR="$ROOT_DIR/dist"
DEB_DIR="$ROOT_DIR/deb"
APPIMAGE_DIR="$ROOT_DIR/appimage/URUS-DustMeter.AppDir"
VERSION_FILE="$ROOT_DIR/VERSION"
PORT=64623   # фиксированный порт

# ---- Версионирование ----
if [ ! -f "$VERSION_FILE" ]; then
  echo "0.0.0" > "$VERSION_FILE"
fi

if [ -n "$1" ]; then
  NEW_VERSION="$1"
else
  VERSION=$(cat "$VERSION_FILE")
  IFS='.' read -r MAJOR MINOR PATCH <<< "$VERSION"
  PATCH=$((PATCH + 1))
  NEW_VERSION="$MAJOR.$MINOR.$PATCH"
fi

echo "$NEW_VERSION" > "$VERSION_FILE"
echo "🚀 Начинаю сборку $APP_NAME v$NEW_VERSION (порт $PORT)"
mkdir -p "$DIST_DIR"

# ---- Проверка зависимостей ----
echo "🔍 Проверка зависимостей..."
deps=("go" "dpkg-deb" "makensis" "x86_64-w64-mingw32-gcc" "appimagetool" "convert")
for dep in "${deps[@]}"; do
  if ! command -v $dep &>/dev/null; then
    echo "❌ $dep не найден."
    case $dep in
      go) sudo apt install -y golang ;;
      dpkg-deb) sudo apt install -y dpkg-dev ;;
      makensis) sudo apt install -y nsis ;;
      x86_64-w64-mingw32-gcc) sudo apt install -y mingw-w64 ;;
      appimagetool)
        wget -q https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-x86_64.AppImage -O appimagetool
        chmod +x appimagetool
        sudo mv appimagetool /usr/local/bin/appimagetool
        ;;
      convert) sudo apt install -y imagemagick ;;
    esac
  fi
done
echo "✅ Все зависимости на месте."

# ---- Очистка ----
echo "🧹 Очистка..."
go clean -modcache
rm -f go.sum
rm -rf "$DIST_DIR"/*

# ---- Зависимости Go ----
echo "📦 go mod tidy"
export GOSUMDB=off
export GOPROXY=direct
go mod tidy

# ---- Подготовка ресурсов ----
echo "🖼 Подготовка .desktop, иконки и AppStream..."
mkdir -p "$DEB_DIR/usr/share/applications" \
         "$DEB_DIR/usr/share/icons/hicolor/512x512/apps" \
         "$DEB_DIR/usr/share/metainfo"

mkdir -p "$APPIMAGE_DIR/usr/share/applications" \
         "$APPIMAGE_DIR/usr/share/icons/hicolor/512x512/apps" \
         "$APPIMAGE_DIR/usr/share/metainfo" \
         "$APPIMAGE_DIR/usr/bin"
# Копируем .desktop
cp -f "assets/$APP_NAME.desktop" "$DEB_DIR/usr/share/applications/$APP_NAME.desktop"
cp -f "assets/$APP_NAME.desktop" "$APPIMAGE_DIR/usr/share/applications/$APP_NAME.desktop"

# Копируем иконку (512x512, прозрачная)
cp -f assets/icons/icon-512.png "$DEB_DIR/usr/share/icons/hicolor/512x512/apps/$APP_NAME.png"
cp -f assets/icons/icon-512.png "$APPIMAGE_DIR/usr/share/icons/hicolor/512x512/apps/$APP_NAME.png"

# Копируем AppStream metadata (только одно имя!)
cp -f assets/city.urus.dustmeter.metainfo.xml \
   "$DEB_DIR/usr/share/metainfo/city.urus.dustmeter.metainfo.xml"
cp -f assets/city.urus.dustmeter.metainfo.xml \
   "$APPIMAGE_DIR/usr/share/metainfo/city.urus.dustmeter.metainfo.xml"

# ---- Linux: статический бинарь ----
echo "🐧 Сборка Linux (static) и упаковка (deb + AppImage)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embed -o "$APPIMAGE_DIR/usr/bin/$APP_NAME" -ldflags="-s -w" .

# DEB + AppImage через Makefile
make deb VERSION=$NEW_VERSION
cp -f "assets/$APP_NAME.desktop" "$APPIMAGE_DIR/$APP_NAME.desktop"
cp -f assets/icons/icon-512.png "$APPIMAGE_DIR/$APP_NAME.png"
make appimage VERSION=$NEW_VERSION

# ---- Windows: exe ----
echo "🪟 Сборка Windows exe (static)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags embed -o "$DIST_DIR/$APP_NAME-$NEW_VERSION.exe" -ldflags="-H=windowsgui -s -w" .
make installer VERSION=$NEW_VERSION || true

# ---- macOS ----
echo "🍏 Сборка macOS..."
GOOS=darwin GOARCH=amd64 go build -tags embed -o "$DIST_DIR/$APP_NAME-$NEW_VERSION-macos" -ldflags="-s -w" || true

echo "🎉 Сборка завершена!"
echo "📂 Артефакты лежат в: $DIST_DIR"