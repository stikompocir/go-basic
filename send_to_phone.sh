#!/data/data/com.termux/files/usr/bin/bash

# Skrip untuk copy file/folder dari Termux ke storage HP

if [ -z "$1" ]; then
  echo "❌ Gunakan: send_to_phone <file/folder> [target_folder]"
  echo "📂 Target default: ~/storage/shared/"
  exit 1
fi

SOURCE=$1
TARGET=${2:-~/storage/downloads/}

cp -r "$SOURCE" "$TARGET"

echo "✅ $SOURCE berhasil dicopy ke $TARGET"
