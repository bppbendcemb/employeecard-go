@echo off
echo [INFO] Preparing to build for Windows 7...
echo [INFO] Setting Go environment variables...

:: Set target OS and Architecture
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=1

:: Fyne might require some specific tags if you encounter issues
:: go build -ldflags "-H=windowsgui" -o nfc-manager-win7.exe .

echo [INFO] Building...
go build -o nfc-manager-win7.exe .

if %ERRORLEVEL% EQU 0 (
    echo [SUCCESS] Build completed: nfc-manager-win7.exe
    echo [TIP] If the app fails to start on Windows 7 due to graphics issues, 
    echo       run it with 'set FYNE_RENDER=software' in the terminal first.
) else (
    echo [ERROR] Build failed. Please check if Go 1.20 is installed and correctly configured.
)

pause
