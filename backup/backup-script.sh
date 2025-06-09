
#!/bin/bash

# Simple Weekly Backup Script
# Backs up each server individually

# Configuration
BACKUP_DIR="/home/devops/backups"
SSH_KEY="/home/devops/.ssh/backup_key"
DATE=$(date +%Y-%m-%d)

# Create backup directory if it doesn't exist
mkdir -p $BACKUP_DIR

# Function to backup a single server
backup_server() {
    local server_name=$1
    local server_ip=$2
    
    echo "=== Starting backup of $server_name ==="
    
    # Create temporary directory for this server
    temp_dir="/tmp/backup_${server_name}_${DATE}"
    mkdir -p $temp_dir
    
    # Backup user home directory
    echo "Backing up /home/devops from $server_name..."
    rsync -av -e "ssh -i $SSH_KEY" devops@${server_ip}:/home/devops/ $temp_dir/home-devops/
    
    # Backup important system configs
    echo "Backing up system configs from $server_name..."
    ssh -i $SSH_KEY devops@${server_ip} "sudo tar -czf /tmp/etc-configs.tar.gz /etc/ssh /etc/ufw /etc/fail2ban /etc/wireguard /etc/sysctl.conf /etc/apt/apt.conf.d 2>/dev/null || true"
    scp -i $SSH_KEY devops@${server_ip}:/tmp/etc-configs.tar.gz $temp_dir/
    ssh -i $SSH_KEY devops@${server_ip} "sudo rm -f /tmp/etc-configs.tar.gz"
    
    # Get list of installed packages
    echo "Getting package list from $server_name..."
    ssh -i $SSH_KEY devops@${server_ip} "dpkg --get-selections" > $temp_dir/installed-packages.txt
    
    # Create final compressed backup
    echo "Creating compressed backup for $server_name..."
    tar -czf $BACKUP_DIR/${server_name}_weekly_backup_${DATE}.tar.gz -C /tmp backup_${server_name}_${DATE}
    
    # Cleanup temporary directory
    rm -rf $temp_dir
    
    echo "=== Backup of $server_name completed ==="
    echo ""
}

# Main backup process
echo "Starting weekly backup process - $(date)"
echo "=========================================="

# Backup each server
backup_server "loadbalancer" "192.168.33.10"
backup_server "appserver" "192.168.33.20"
backup_server "webserver1" "192.168.33.31"
backup_server "webserver2" "192.168.33.32"

# Cleanup old backups (keep only last 4 weeks)
echo "Cleaning up old backups..."
find $BACKUP_DIR -name "*_weekly_backup_*.tar.gz" -mtime +28 -delete

echo "=========================================="
echo "Weekly backup process completed - $(date)"
echo "Backups stored in: $BACKUP_DIR"
echo ""
ls -lh $BACKUP_DIR