#!/bin/bash

# Packaging script example (requires fpm)
# Install fpm: gem install fpm

VERSION="1.0.0"
NAME="visblaze-agent"
BIN_PATH="./bin/visblaze-agent"

if [ ! -f "$BIN_PATH" ]; then
    echo "Binary not found. Run 'make build' first."
    exit 1
fi

# Create directory structure for package
mkdir -p build/usr/local/bin
mkdir -p build/etc/systemd/system
cp $BIN_PATH build/usr/local/bin/

# Create systemd service file
cat <<EOF > build/etc/systemd/system/visblaze.service
[Unit]
Description=Visblaze Linux Agent
After=network.target

[Service]
ExecStart=/usr/local/bin/visblaze-agent
Restart=always
User=root
Environment=API_PORT=8080

[Install]
WantedBy=multi-user.target
EOF

# Build DEB
echo "Building .deb..."
fpm -s dir -t deb -n $NAME -v $VERSION \
    -C build \
    --description "Visblaze Linux Security Agent" \
    --after-install scripts/postinstall.sh \
    usr/local/bin/visblaze-agent=/usr/local/bin/visblaze-agent \
    etc/systemd/system/visblaze.service=/etc/systemd/system/visblaze.service

# Build RPM
echo "Building .rpm..."
fpm -s dir -t rpm -n $NAME -v $VERSION \
    -C build \
    --description "Visblaze Linux Security Agent" \
    usr/local/bin/visblaze-agent=/usr/local/bin/visblaze-agent \
    etc/systemd/system/visblaze.service=/etc/systemd/system/visblaze.service

echo "Done."
