#!/bin/bash
set -e

# Deployment script for GCP VM

VM_INSTANCE=${1:-prompt-universe-vm}
ZONE=${2:-us-central1-a}

echo "Building application for Linux..."
GOOS=linux GOARCH=amd64 go build -o prompt-universe cmd/api/main.go

echo "Uploading binary to VM: $VM_INSTANCE"
gcloud compute scp prompt-universe $VM_INSTANCE:~/prompt-universe --zone=$ZONE

echo "Uploading systemd service file..."
gcloud compute scp prompt-universe.service $VM_INSTANCE:~/prompt-universe.service --zone=$ZONE

echo "Setting up service on VM..."
gcloud compute ssh $VM_INSTANCE --zone=$ZONE --command="
    sudo mv ~/prompt-universe /usr/local/bin/prompt-universe
    sudo chmod +x /usr/local/bin/prompt-universe
    sudo mv ~/prompt-universe.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable prompt-universe
    sudo systemctl restart prompt-universe
    sudo systemctl status prompt-universe
"

echo "Deployment complete!"
echo "Check logs with: gcloud compute ssh $VM_INSTANCE --zone=$ZONE --command='sudo journalctl -u prompt-universe -f'"
