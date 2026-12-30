# IoT Dashboard 🚧
Go web server for running a home automation dashboard on a local network (in development).
Runs on a Debian home server with Docker, or directly on a Raspberry Pi.

## Technologies
- Go
- Vue.js
- TailwindCSS
- Docker

## Run on a Debian home server with Docker

These steps go from a fresh Debian install to the running dashboard. The image builds the frontend and the Go server, so Go, Node.js and pnpm aren't needed on the server. Replace `user` and `server` with your own user and host name.

### 1. Connect to the server

```sh
ssh user@server
```

If the name doesn't resolve, run `hostname -I` on the server and use its IP address. A DHCP reservation in the router keeps that address from changing.

The steps use `sudo`. If Debian says `sudo: command not found` or that the user is not in the sudoers file, set it up as root, then log out and back in:

```sh
su -
apt update && apt install sudo
/usr/sbin/usermod -aG sudo user
exit
```

### 2. Install Docker and Git

Skip to step 3 if `docker compose version` and `git --version` both work.

Add Docker's apt repository:

```sh
sudo apt update
sudo apt install ca-certificates curl git
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

sudo tee /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/debian
Suites: $(. /etc/os-release && echo "$VERSION_CODENAME")
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
EOF
```

Install Docker and check it:

```sh
sudo apt update
sudo apt install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo docker run --rm hello-world
```

If apt reports conflicts with `docker.io` or `docker-compose`, see [Docker's Debian guide](https://docs.docker.com/engine/install/debian/).

To run `docker` without `sudo`, add your user to the `docker` group, then log out and back in. Members of this group effectively have root access.

```sh
sudo usermod -aG docker $USER
```

### 3. Get the code

```sh
mkdir -p ~/apps
cd ~/apps
git clone -b dev https://github.com/leon-luna-ray/iot_dashboard.git
cd iot_dashboard
```

Run all the commands below from this folder. Elsewhere, Git answers `not a git repository` and Compose answers `no configuration file provided`.

### 4. Change the settings (optional)

The dashboard runs without any settings. To change some, create a `.env` file next to `compose.yaml` with `nano .env`:

```sh
# Port on the server, 9090 by default
IOT_PORT=9090

# Qingping sensor credentials
QP_APP_KEY=xxxx
QP_APP_SECRET=xxxx
```

Git ignores this file, so keep a copy of the values somewhere safe. After a change, run `docker compose up -d`.

### 5. Start it

```sh
docker compose up -d --build
docker compose ps
curl -I http://localhost:9090
```

The first build takes the longest. `ps` should show the service as `Up` and `curl` should show `200 OK`.

Open `http://server:9090` from another device on the network. Readings show 0 and the status says "Sensor offline" until a sensor responds. The container starts again by itself after a reboot.

The dashboard has no login, so keep it on the home network and don't forward its port in the router.

### 6. Update it

```sh
git pull
docker compose up -d --build
docker image prune
```

The last command removes old image layers, and asks first.

### Everyday commands

| Task | Command |
| --- | --- |
| Status | `docker compose ps` |
| Logs | `docker compose logs -f` |
| Restart | `docker compose restart` |
| Stop and remove the container | `docker compose down` |

### Troubleshooting

- **`permission denied` on the Docker socket**: use `sudo`, or add your user to the `docker` group (step 2) and log in again.
- **`port is already allocated` or `address already in use`**: set another `IOT_PORT` (step 4), then run `docker compose up -d`. `sudo ss -tlnp` lists the ports in use.
- **Works on the server but not on other devices**: check the address with `hostname -I`, and check for a firewall with `sudo ufw status`.
- **"Sensor offline" with credentials set**: look for errors in the logs, then check that the sensor is online in the Qingping app.

## Run without Docker

### Prerequisites

- Raspberry Pi
- Go installed
- Node.js installed
- Pnpm installed
- Git installed

## Setup

### 1. Clone the Repository

Clone the repository to your Raspberry Pi and navigate to the project directory:

```sh
git clone https://github.com/leon-luna-ray/iot_dashboard.git
cd ./backend
```

### 2. Initialize Go Modules (if needed)

If project does not already have a `go.mod` file, initialize Go modules:

```sh
go mod init github.com/leon-luna-ray/iot_dashboard
```

### 3. Build the frontend
If pnpm is not already installed, you can install it using npm:

```sh
npm install -g pnpm
```

Navigate to the frontend directory and build the Vue.js application using pnpm:

```sh
cd frontend
pnpm install
pnpm run build
```

### 4. Add enviorment variables (if needed)
Add the needed enivorment variables for connecting to external APIs. Follow .env.example.

If you're connected to the RaspberryPi via SSH you can create the file inside the project directory with nano.

```sh
nano .env
```

### 5. Build the Go Application

Build the Go application and place the binary in the desired directory:

```sh
go build -o ./bin
```

### 6. Create a Systemd Service

Create a systemd service file to run the application on boot:

```sh
sudo nano /etc/systemd/system/iot_dashboard.service
```

Add service updating your relative path:

```sh
[Unit]
Description=IoT Dashboard Service
After=network.target

[Service]
ExecStart=/home/user/Apps/iot_dashboard
Restart=always
User=user
Group=user
Environment=PATH=/usr/bin:/usr/local/bin
Environment=GO_ENV=production
WorkingDirectory=/home/user/Apps

[Install]
WantedBy=multi-user.target
```

### 7. Reload Systemd and Enable the Service

Reload systemd to recognize the new service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable iot_dashboard.service
```

### 8. Start the Service

Start the service:

```sh
sudo systemctl start iot_dashboard.service
sudo systemctl status iot_dashboard.service
```


## Updates

To update the application with the latest changes from the main branch, follow these steps:

### 1. Pull the Latest Changes

Navigate to the project directory and pull the latest changes from the main branch:

```sh
cd ./iot_dashboard
git pull origin main
```
### 2. Build the frontend frontend

Navigate to the frontend directory and rebuild the Vue.js application using pnpm:

```sh
cd frontend
pnpm install
pnpm run build
```

### 3. Build the Go Application

Rebuild the Go application and place the binary in the desired directory:

```sh
cd ../backend
go mod tidy
go build -o ./bin
```

### 4. Restart the Service

Restart the systemd service to apply the updates:

```sh
sudo systemctl restart iot_dashboard.service
```

### 5. Check the Service Status

Ensure the service is running correctly:

```sh
sudo systemctl status iot_dashboard.service
```

## Management Commands

Use the following commands to manage the service:

- **Check the status of the service**:
  ```sh
  sudo systemctl status iot_dashboard.service
  ```
- **Start the service**:
  ```sh
  sudo systemctl start iot_dashboard.service
  ```

- **Stop the service**:
  ```sh
  sudo systemctl stop iot_dashboard.service
  ```
- **Restart the service**:
  ```sh
  sudo systemctl restart iot_dashboard.service
  ```

- **Enable the service to start on boot**:
  ```sh
  sudo systemctl enable iot_dashboard.service
  ```

- **Disable the service from starting on boot**:
    ```sh
    sudo systemctl disable iot_dashboard.service
    ```
