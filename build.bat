@echo off
echo Compilation de Keep Awake (un seul exe, sans console)...
set "PATH=%USERPROFILE%\go\bin;%LOCALAPPDATA%\Microsoft\WinGet\Packages\BrechtSanders.WinLibs.POSIX.UCRT_Microsoft.Winget.Source_8wekyb3d8bbwe\mingw64\bin;%PATH%"
set CGO_ENABLED=1
go-winres make 2>nul
go build -ldflags="-s -w -H=windowsgui" -o keep-awake.exe .
if %ERRORLEVEL% equ 0 (
  echo.
  echo OK : keep-awake.exe cree. Vous pouvez le deplacer ou le copier ou vous voulez.
) else (
  echo Erreur. Verifiez que Go et WinLibs GCC sont installes.
  exit /b 1
)
