@echo off
where mc.exe >nul 2>&1 || exit /b 1
if not defined MINIO_ROOT_USER exit /b 1
if not defined MINIO_ROOT_PASSWORD exit /b 1
if not defined S3_BUCKET exit /b 1
mc.exe alias set local http://localhost:9000 "%MINIO_ROOT_USER%" "%MINIO_ROOT_PASSWORD%" || exit /b 1
mc.exe mb --ignore-existing "local/%S3_BUCKET%" || exit /b 1
