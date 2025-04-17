# Infrastructure Insight 🧐

## Phase 1: Prepare Servers for Containerization

### Install Docker on All Servers

```bash

# Connect to each server
ssh devops@<server-ip>  # Using your secured SSH connection

# Update package lists
sudo apt update

# Install dependencies
sudo apt install -y apt-transport-https ca-certificates curl software-properties-common gnupg

# Add Docker's official GPG key
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg

# Add Docker repository
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Update package database with Docker packages
sudo apt update

# Install Docker
sudo apt install -y docker-ce docker-ce-cli containerd.io

# Start and enable Docker service
sudo systemctl start docker
sudo systemctl enable docker

# Verify Docker installation
sudo docker --version
sudo docker run hello-world
```

### Configure User Permissions

```bash

# Add devops user to docker group
sudo usermod -aG docker devops

# Apply the new group membership
newgrp docker

# Verify docker commands work without sudo
docker run hello-world
```

### Set up Docker to use your existing network infrastructure

```bash

# Create a custom Docker network for your applications
docker network create --driver bridge app-network
# Verify network creation
docker network ls
```
