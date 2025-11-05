@echo off
echo Starting Cross-Compilation...

set OUTPUT_DIR=./releases
if not exist %OUTPUT_DIR% mkdir %OUTPUT_DIR%

REM --- 1. Build for Windows ---
echo.
echo Building for Windows (amd64)...
set GOOS=windows
set GOARCH=amd64
go build -o %OUTPUT_DIR%/todo-windows-amd64.exe .
if %errorlevel% neq 0 (
    echo [ERROR] Windows build failed!
    goto :eof
)

REM --- 2. Build for Linux ---
echo.
echo Building for Linux (amd64)...
set GOOS=linux
set GOARCH=amd64
go build -o %OUTPUT_DIR%/todo-linux-amd64 .
if %errorlevel% neq 0 (
    echo [ERROR] Linux build failed!
    goto :eof
)

REM --- 3. Build for macOS (Darwin) ---
echo.
echo Building for macOS (amd64)...
set GOOS=darwin
set GOARCH=amd64
go build -o %OUTPUT_DIR%/todo-macos-amd64 .
if %errorlevel% neq 0 (
    echo [ERROR] macOS build failed!
    goto :eof
)

echo.
echo Compilation complete! Binaries are in the 'releases' folder.
echo You are now ready to create a GitHub Release.
