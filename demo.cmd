@echo off
setlocal
set "base=http://127.0.0.1:8080"
echo GET /health
curl.exe -i -sS %base%/health
echo.
pause
echo GET /orders
curl.exe -i -sS %base%/orders
echo.
pause
echo GET /orders with X-API-Key: local-demo-key
curl.exe -i -sS -H "X-API-Key: local-demo-key" %base%/orders
echo.
pause
