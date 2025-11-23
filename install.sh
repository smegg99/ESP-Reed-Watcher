#!/usr/bin/env bash
set -euo pipefail

SERVICE_NAME="esp-reed-watcher"
BINARY_NAME="esp-reed-watcher"
INSTALL_DIR="$HOME/.local/bin"
SYSTEMD_USER_DIR="$HOME/.config/systemd/user"
SERVICE_FILE="$SYSTEMD_USER_DIR/${SERVICE_NAME}.service"

echo "installing: $SERVICE_NAME"

mkdir -p "$INSTALL_DIR"

if [ ! -f "./${BINARY_NAME}" ]; then
  echo "building the binary..."
  if ! command -v go &> /dev/null; then
    echo "go is not installed"
    exit 1
  fi
  go build -o "${BINARY_NAME}" main.go
  if [ ! -f "./${BINARY_NAME}" ]; then
    echo "build failed, binary not found"
    exit 1
  fi
fi

cp "./${BINARY_NAME}" "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/$BINARY_NAME"
echo "binary installed to: $INSTALL_DIR/$BINARY_NAME"

mkdir -p "$SYSTEMD_USER_DIR"

cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=ESP Reed Watcher

[Service]
ExecStart=%h/.local/bin/${BINARY_NAME}
Restart=on-failure
RestartSec=2

[Install]
WantedBy=default.target
EOF

echo "service file written to: $SERVICE_FILE"

systemctl --user daemon-reload
systemctl --user enable --now "${SERVICE_NAME}.service"

systemctl --user status "${SERVICE_NAME}.service" --no-pager