# ============================================================
# URUS DustMeter Makefile
# ============================================================

APP_NAME   = urus-dustmeter
VERSION    ?= 1.0.0
ARCH       = amd64

ROOT_DIR     := $(CURDIR)
DIST_DIR     := $(ROOT_DIR)/dist
DEB_DIR      := $(ROOT_DIR)/deb
APPIMAGE_DIR := $(ROOT_DIR)/appimage/URUS-DustMeter.AppDir

BIN_SRC      := $(ROOT_DIR)/uruspmui
BIN_NAME     := $(APP_NAME)

# ============================================================
# Цели по умолчанию
all: linux deb appimage windows installer mac dmg

# ============================================================
# Linux
# ============================================================

linux:
	@echo "==> Сборка Linux бинарника (embed, static)"
	CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH) go build -tags embed -o $(BIN_SRC) -ldflags="-s -w" .

deb: linux
	@echo "==> Подготовка DEB пакета"
	@mkdir -p $(DIST_DIR)
	@cp $(BIN_SRC) $(DEB_DIR)/usr/bin/$(BIN_NAME)
	@cp assets/$(APP_NAME).desktop $(DEB_DIR)/usr/share/applications/$(APP_NAME).desktop
	@if [ ! -f assets/icons/icon-256.png ]; then \
		echo "==> Генерация иконки 256x256 из 512x512"; \
		convert assets/icons/icon-512.png -resize 256x256 assets/icons/icon-256.png; \
	fi
	@cp assets/icons/icon-256.png $(DEB_DIR)/usr/share/icons/hicolor/256x256/apps/$(APP_NAME).png
	@dpkg-deb --build $(DEB_DIR) $(DIST_DIR)/$(APP_NAME)_$(VERSION)_$(ARCH).deb
	@echo "==> DEB пакет готов: $(DIST_DIR)/$(APP_NAME)_$(VERSION)_$(ARCH).deb"

appimage: linux
	@echo "==> Подготовка AppImage"
	@mkdir -p $(DIST_DIR)
	@cp $(BIN_SRC) $(APPIMAGE_DIR)/usr/bin/$(BIN_NAME)
	@cp assets/$(APP_NAME).desktop $(APPIMAGE_DIR)/usr/share/applications/$(APP_NAME).desktop
	@cp assets/icons/icon-512.png $(APPIMAGE_DIR)/usr/share/icons/hicolor/512x512/apps/$(APP_NAME).png
	# Дублируем в корень AppDir (для appimagetool)
	@cp assets/$(APP_NAME).desktop $(APPIMAGE_DIR)/$(APP_NAME).desktop
	@cp assets/icons/icon-512.png $(APPIMAGE_DIR)/$(APP_NAME).png
	@appimagetool $(APPIMAGE_DIR) $(DIST_DIR)/URUS-DustMeter-$(VERSION)-x86_64.AppImage
	@echo "==> AppImage готов: $(DIST_DIR)/URUS-DustMeter-$(VERSION)-x86_64.AppImage"

# ============================================================
# Windows
# ============================================================

windows:
	@echo "==> Сборка Windows бинарника (embed, static)"
	@mkdir -p $(DIST_DIR)/win
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags embed -o $(DIST_DIR)/win/$(APP_NAME).exe -ldflags="-H=windowsgui -s -w" .

installer: windows
	@echo "==> Сборка Windows установщика (.exe)"
	@makensis -DVERSION=$(VERSION) -DOUT_DIR=$(DIST_DIR) win/installer.nsi
	@echo "==> Windows установщик готов: $(DIST_DIR)/URUS-DustMeter-Setup-$(VERSION).exe"

# ============================================================
# macOS
# ============================================================

mac:
	@echo "==> Сборка macOS бинарника (embed)"
	GOOS=darwin GOARCH=amd64 go build -tags embed -o $(DIST_DIR)/$(APP_NAME) -ldflags="-s -w" .

dmg: mac
	@echo "==> Подготовка macOS .app"
	@mkdir -p "$(DIST_DIR)/URUS DustMeter.app/Contents/MacOS"
	@mkdir -p "$(DIST_DIR)/URUS DustMeter.app/Contents/Resources"

	# бинарь
	@cp $(DIST_DIR)/$(APP_NAME) "$(DIST_DIR)/URUS DustMeter.app/Contents/MacOS/$(APP_NAME)"

	# иконка (.icns, не PNG!)
	@cp assets/icons/icon.icns "$(DIST_DIR)/URUS DustMeter.app/Contents/Resources/icon.icns"

	# Info.plist
	@cp mac/Info.plist "$(DIST_DIR)/URUS DustMeter.app/Contents/Info.plist"

	# создаем .dmg
	hdiutil create -volname "URUS DustMeter" -srcfolder "$(DIST_DIR)/URUS DustMeter.app" -ov -format UDZO "$(DIST_DIR)/URUS-DustMeter-$(VERSION).dmg"

	@echo "==> macOS .dmg готов: $(DIST_DIR)/URUS-DustMeter-$(VERSION).dmg"

# ============================================================
# Release (все платформы)
# ============================================================

release: clean linux deb appimage windows installer mac dmg
	@echo "================================================"
	@echo "✅ Все сборки завершены! Готовые пакеты:"
	@ls -lh $(DIST_DIR)
	@echo "================================================"

# ============================================================
# Очистка
# ============================================================

clean:
	@echo "==> Очистка"
	@rm -rf $(DIST_DIR)/*
	@rm -f $(BIN_SRC)

.PHONY: all linux deb appimage windows installer mac dmg release clean
