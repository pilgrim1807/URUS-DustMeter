Unicode true
!include "LogicLib.nsh"

!define APPNAME "URUS DustMeter"
!define APPEXE  "urus-dustmeter.exe"
!define COMPANY "URUS Team"

!ifndef VERSION
!define VERSION "1.0.0"
!endif

!ifndef OUT_DIR
!define OUT_DIR "dist"
!endif

OutFile "${OUT_DIR}/URUS-DustMeter-Setup-${VERSION}.exe"
InstallDir "$PROGRAMFILES\${APPNAME}"
InstallDirRegKey HKLM "Software\${COMPANY}\${APPNAME}" "Install_Dir"

RequestExecutionLevel admin
SetCompressor lzma

Icon "win/icon.ico"
UninstallIcon "win/icon.ico"

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section "Install"
  SetRegView 64
  SetOutPath "$INSTDIR"

  ; копируем exe и иконку
  File "dist/win/${APPEXE}"
  File "win/icon.ico"

  ; сохраняем путь установки
  WriteRegStr HKLM "Software\${COMPANY}\${APPNAME}" "Install_Dir" "$INSTDIR"

  ; добавляем в список программ
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}" "DisplayName"    "${APPNAME}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}" "UninstallString" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}" "DisplayIcon"     "$INSTDIR\${APPEXE}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}" "Publisher"       "${COMPANY}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}" "DisplayVersion"  "${VERSION}"

  ; создаём ярлыки
  CreateShortcut "$SMPROGRAMS\${APPNAME}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\icon.ico"
  CreateShortcut "$DESKTOP\${APPNAME}.lnk"    "$INSTDIR\${APPEXE}" "" "$INSTDIR\icon.ico"

  ; деинсталлятор
  WriteUninstaller "$INSTDIR\Uninstall.exe"
SectionEnd

Section "Uninstall"
  SetRegView 64
  Delete "$INSTDIR\${APPEXE}"
  Delete "$INSTDIR\icon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir  "$INSTDIR"

  Delete "$SMPROGRAMS\${APPNAME}.lnk"
  Delete "$DESKTOP\${APPNAME}.lnk"

  DeleteRegKey   HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPNAME}"
  DeleteRegKey   HKLM "Software\${COMPANY}\${APPNAME}"
SectionEnd
