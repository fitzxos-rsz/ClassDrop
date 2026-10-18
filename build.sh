#!/bin/sh
set -e

echo "Compilando aplicación..."
go build -o app ./backend/cmd
echo "Compilación exitosa: ./app"
