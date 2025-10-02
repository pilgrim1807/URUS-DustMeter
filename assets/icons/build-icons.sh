#!/bin/bash

set -e

echo "▶ Создаю Linux desktop иконку..."

# Linux AppImage / DEB
mkdir -p usr/share/icons/hicolor/512x512/apps/
cp icon-512.png usr/share/icons/hicolor/512x512/apps/urus-dustmeter.png
cp icon-512.png .DirIcon

echo "✅ .desktop icon и .DirIcon установлены."

# .desktop файл
cat > urus-dustmeter.desktop <<EOF
[Desktop Entry]
Name=URUS DustMeter
GenericName=Air Quality Monitor
Comment=Мониторинг PM2.5, PM10, влажности и температуры
Exec=urus-dustmeter
TryExec=urus-dustmeter
Icon=urus-dustmeter
Terminal=false
Type=Application
Categories=Science;Utility;
StartupNotify=true
Keywords=PM2.5;PM10;Dust;Air;Sensor;Monitor;IoT;URUS;
X-GNOME-FullName=URUS DustMeter
X-AppImage-Version=0.0.21
MimeType=application/x-executable;
EOF

echo "✅ .desktop файл создан."

echo "▶ Создаю Windows .ico..."

# Windows .ico
convert icon-16.png icon-32.png icon-48.png icon-64.png icon-128.png icon-256.png icon.ico
echo "✅ icon.ico готов."

cat > resource.rc <<EOF
IDI_ICON1 ICON "icon.ico"
EOF

echo "✅ resource.rc готов."

echo "▶ Создаю macOS .icns..."

mkdir -p icon.iconset
cp icon-16.png     icon.iconset/icon_16x16.png
cp icon-32.png     icon.iconset/icon_32x32.png
cp icon-64.png     icon.iconset/icon_64x64.png
cp icon-128.png    icon.iconset/icon_128x128.png
cp icon-256.png    icon.iconset/icon_256x256.png
cp icon-512.png    icon.iconset/icon_512x512.png
cp icon-512.png    icon.iconset/icon_512x512@2x.png

iconutil -c icns icon.iconset -o icon.icns
echo "✅ icon.icns готов."

echo "🎉 Все иконки успешно сгенерированы."
