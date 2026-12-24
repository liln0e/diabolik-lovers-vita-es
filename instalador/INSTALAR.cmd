@echo off
setlocal
title Diabolik Lovers en castellano - instalador
if not exist "%~dp0archivos\instalador.ps1" goto sinzip
if not exist "%~dp0archivos\parche.xdelta" goto sinzip
set "PS=%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe"
if exist "%SystemRoot%\Sysnative\WindowsPowerShell\v1.0\powershell.exe" set "PS=%SystemRoot%\Sysnative\WindowsPowerShell\v1.0\powershell.exe"
echo.
echo   Abriendo el instalador...
echo   Deja esta ventana abierta: se cierra sola al terminar.
echo.
"%PS%" -NoProfile -STA -ExecutionPolicy Bypass -File "%~dp0archivos\instalador.ps1"
if errorlevel 1 goto fallo
exit /b 0

:sinzip
echo.
echo   Faltan archivos. Seguramente has abierto esto desde dentro del ZIP.
echo   Clic derecho en el ZIP, "Extraer todo", y abre INSTALAR.cmd
echo   desde la carpeta que se crea.
echo.
pause
exit /b 1

:fallo
echo.
echo   El instalador no se ha podido abrir. Tu juego no se ha tocado.
echo   Copia el texto de arriba y cuentalo aqui, o usa la guia manual:
echo   https://github.com/liln0e/diabolik-lovers-vita-es/issues
echo.
pause
exit /b 1
