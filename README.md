# IoT Dashboard

[![Last commit](https://img.shields.io/github/last-commit/leon-luna-ray/iot_dashboard/dev)](https://github.com/leon-luna-ray/iot_dashboard/commits/dev)
[![Node version](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fleon-luna-ray%2Fiot_dashboard%2Fdev%2Ffrontend%2Fpackage.json&query=%24.engines.node&label=node&color=339933)](./frontend/package.json)

A home dashboard for air sensors and thermostats. It works with Qingping and Lennox iComfort, and other brands can be added as modules. It shows the air inside right now, the weather outside, and how the air has changed over the last day, week and month.

**Try it:** [iot-dashboard-demo.rayluna.workers.dev](https://iot-dashboard-demo.rayluna.workers.dev/). This site is only a demo: its readings are made up, and it isn't connected to any real sensors.

This is a personal project. I use it locally at home, where it runs in Docker on my own Debian server.

![Dashboard with a small row for the time and outside weather above soft rounded blocks in moss green, rain blue, salmon and lichen yellow, with serif text](./docs/images/dashboard.png)

## Quick start

To run it on your own computer and open it from any device on the home network. [Docker](https://docs.docker.com/get-started/get-docker/) must be running.

```sh
git clone https://github.com/leon-luna-ray/iot_dashboard.git
cd iot_dashboard
docker compose up -d --build
```

The first build takes a few minutes. Then open:

- **On this computer:** http://localhost:9090
- **On a phone or another computer:** `http://ADDRESS:9090`, with this computer's address. To find it, run `ipconfig getifaddr en0` on a Mac or `hostname -I` on Linux.

The page says "No sensors yet" until you add your sensors in a `.env` file, as described in [Choose the modules](#4-choose-the-modules). Then run `docker compose up -d --build` again.

To stop it and keep the history, run `docker compose down`.

The dashboard has no login, so keep it on the home network. To keep it running all the time, use the [server guide](#run-on-a-debian-home-server-with-docker).

### Already have it? Update it

Go to the folder you cloned, get the latest code and rebuild:

```sh
cd ~/apps/iot_dashboard
git pull
docker compose up -d --build
```

On the server, connect first with `ssh user@server`. If the code is somewhere else, change the path in the first line.

Your history and `.env` settings stay. Reload the page afterwards to see the new version. If something looks wrong, check `docker compose ps` and `docker compose logs`.

## Screenshots

### Dark mode

![The same dashboard in dark mode](./docs/images/dashboard-dark.png)

### Futuristic theme

| Light | Dark |
|---|---|
| ![Dashboard in the Futuristic theme, with white and grey rounded blocks on black](./docs/images/dashboard-futuristic.png) | ![The same theme in dark mode, with near-black blocks and a blue CO₂ block](./docs/images/dashboard-futuristic-dark.png) |

### Color blocks theme

| Light | Dark |
|---|---|
| ![Dashboard in the Color blocks theme, with a graphite temperature block and square blocks in grey, orange and peach](./docs/images/dashboard-blocks.png) | ![The same theme in dark mode](./docs/images/dashboard-blocks-dark.png) |

### On a phone

| Live | Sensor offline |
|---|---|
| ![Dashboard on a phone with the time, the outside weather and the temperature](./docs/images/phone.png) | ![Dashboard on a phone with the time when the sensor went offline](./docs/images/phone-offline.png) |

| Settings menu | In Spanish |
|---|---|
| ![Open menu with language, temperature unit, sensor, weather location, theme and light or dark](./docs/images/phone-menu.png) | ![The same page in Spanish](./docs/images/phone-spanish.png) |

## Features

- **Live readings:** temperature, humidity, CO₂, PM2.5, PM10 and battery. The page updates by itself when a new reading arrives, about once a minute.
- **Time and outside weather:** a clock, the conditions outside, and the outdoor air quality. Enter a city or ZIP code in the menu to set the location.
- **History:** tap a reading to chart it over 24 hours, 7 days or 30 days.
- **Spike log:** when PM2.5 went above 35 µg/m³ or CO₂ above 1000 ppm, for how long, and the peak.
- **Month by time of day:** a grid that shows which parts of the day run highest.
- **Export:** download every saved reading as a CSV file.
- **Thermostat:** its temperature, target and mode, whether it is heating or cooling, and how long it ran. It only reads, so the page can't change the thermostat.
- **Units:** switch between °F and °C in the menu. The browser remembers your choice.
- **English or Spanish:** the page starts in your device's language. Choose another one in the menu, and the browser remembers it. Names that come from the sensors stay as they are.
- **Modules:** each sensor brand is a separate container that you turn on or off. The page shows blocks for what your devices measure. If several measure the air, choose which one to show in the menu.
- **Themes:** Gentle, Color blocks or Futuristic, each in light and dark. Gentle, in the greens and greys of a Pacific Northwest forest, is the default. The page follows your device's light or dark setting until you choose one, and the browser remembers your choice.
- **Home screen icon:** add the page to a phone's home screen.

## How it works

```
qingping module ─┐
lennox module   ─┼─> MQTT broker ─> Go server ─> SQLite ─> page
your module     ─┘
```

Each module reads one brand of sensor and sends the readings in a shared format to an MQTT broker, [Mosquitto](https://mosquitto.org/). The Go server saves them in a SQLite database and tells open pages about them with server-sent events. If a module stops, only its devices show as offline. While the Go server restarts, the broker keeps the readings for it.

[modules/README.md](modules/README.md) describes the format and how to add a brand.

- **Qingping:** asks the Qingping cloud for a new reading every minute. On the first run it also imports the past readings that Qingping still has. That was at least 60 days when last checked, and it takes a few minutes in the background. If the module was off for a while, it fetches the readings it missed.
- **Lennox:** reads the thermostat through the Lennox cloud with [lennoxs30api](https://github.com/PeteRager/lennoxs30api), and never changes it. Lennox has no public API for this, so it can stop working when Lennox changes something.

The weather and outdoor air quality come from [Open-Meteo](https://open-meteo.com/), which needs no account. Your browser asks it directly and sends the place you search for and its approximate coordinates. The chosen location is saved in that browser only, so set it once on each device.

## Technologies

- Go
- Vue
- TailwindCSS
- SQLite
- MQTT (Mosquitto)
- Python, for the Lennox module
- Docker

## Project structure

- [demo/](demo): the public demo, a Cloudflare Worker with sample data
- [backend/](backend): the Go server, with the API and the built frontend embedded
- [frontend/](frontend): the Vue app
- [modules/](modules): the sensor modules and their shared format
- [mosquitto/](mosquitto): the settings of the MQTT broker
- [docs/images/](docs/images): README images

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

### 4. Choose the modules

The dashboard runs without any settings, but it needs a module to show readings. Create a `.env` file next to `compose.yaml` with `nano .env`:

```sh
# Modules to run, separated by commas: qingping, lennox
COMPOSE_PROFILES=qingping,lennox

# Port on the server, 9090 by default
IOT_PORT=9090

# For the qingping module
QP_APP_KEY=xxxx
QP_APP_SECRET=xxxx

# For the lennox module
LENNOX_EMAIL='you@example.com'
LENNOX_PASSWORD='xxxx'
```

The sensor credentials come from the [Qingping developer site](https://developer.qingping.co/).

The Lennox login is the one for the Lennox Home app. Check that it works in the app first. Keep the single quotes, so that characters like `$` and `#` in the password are read correctly. The module is written for the iComfort M30 and uses the Lennox cloud, which the library also supports for the S30 and E30.

The `.env` file holds your passwords as plain text, so let only your user read it:

```sh
chmod 600 .env
```

Git ignores this file, so keep a copy of the values somewhere safe. After a change, run `docker compose up -d`.

To turn a module off later, stop it first, for example with `docker compose rm -sf lennox`, and then take it out of `COMPOSE_PROFILES`. The page keeps showing its device as offline, with its history. [Remove the device](modules/README.md#write-a-module) to hide it.

### 5. Start it

```sh
docker compose up -d --build
docker compose ps
curl -I http://localhost:9090
```

The first build takes the longest. `ps` should show every service as `Up` and `curl` should show `200 OK`.

Open `http://server:9090` from another device on the network. The page says "No sensors yet" until a module sends something. The containers start again by themselves after a reboot.

The dashboard has no login, so keep it on the home network and don't forward its port in the router.

### 6. Update it

```sh
git pull
docker compose up -d --build
docker image prune
```

The last command removes old image layers, and asks first.

Updates keep the history, which is stored apart from the container in a Docker volume named `data`.

#### Update from a version without modules

Before December 30, 2026, the Go server read the sensors itself. If `docker compose config --services` doesn't list `mosquitto`, you have that version.

1. [Back up the history](#7-back-up-the-history).
2. Run `git pull`.
3. Add `COMPOSE_PROFILES=qingping,lennox` to `.env`, with only the modules you use. The other settings stay the same.
4. Start it. `--remove-orphans` removes the old `thermostat` container, which would otherwise interfere with the new one:

   ```sh
   docker compose up -d --build --remove-orphans
   docker compose logs iot-dashboard
   ```

The log says how many saved rows were moved. The old tables stay in the database, so the previous version still works with it.

### 7. Back up the history

This saves the volume to `home-air-backup.tgz` in your home folder. Stopping the app first keeps the database file consistent.

```sh
docker compose stop
docker run --rm -v iot_dashboard_data:/data:ro -v "$HOME":/backup alpine tar czf /backup/home-air-backup.tgz -C /data .
docker compose start
```

To restore it, for example on a new server, finish steps 1 to 5 and copy the file to your home folder. This replaces the history that is there now:

```sh
docker compose stop
docker run --rm -v iot_dashboard_data:/data -v "$HOME":/backup:ro alpine sh -c 'test -f /backup/home-air-backup.tgz && rm -rf /data/* && tar xzf /backup/home-air-backup.tgz -C /data'
docker compose start
```

Compose names the volume after the project folder. If yours isn't called `iot_dashboard`, find the name with `docker volume ls`.

> [!WARNING]
> `docker compose down -v` deletes the volume and all saved history. Without `-v`, the history stays.

### Everyday commands

| Task | Command |
| --- | --- |
| Status | `docker compose ps` |
| Logs | `docker compose logs -f` |
| Restart | `docker compose restart` |
| Stop and remove the container, keep the history | `docker compose down` |

### Troubleshooting

- **`permission denied` on the Docker socket**: use `sudo`, or add your user to the `docker` group (step 2) and log in again.
- **`port is already allocated` or `address already in use`**: set another `IOT_PORT` (step 4), then run `docker compose up -d`. `sudo ss -tlnp` lists the ports in use.
- **Works on the server but not on other devices**: check the address with `hostname -I`, and check for a firewall with `sudo ufw status`.
- **"No sensors yet"**: check that `COMPOSE_PROFILES` in `.env` names your modules and that `docker compose ps` lists them. Then look at the log of the module, for example with `docker compose logs qingping`.
- **"Sensor offline"**: look for errors in the log of the module, then check that the sensor is online in the Qingping app.
- **"Thermostat offline"**: it can take a minute or two after a start. After that, run `docker compose logs lennox`:
  - `Lennox refused the login`: correct the login in `.env` and run `docker compose up -d`. Use the login that works in the Lennox Home app, and keep the single quotes around the password. Until a restart, it only tries again every 30 minutes, so that the account isn't locked.
  - Other Lennox errors: check the thermostat in the Lennox Home app. If it works there, Lennox may have changed something. Look for a newer version of [lennoxs30api](https://github.com/PeteRager/lennoxs30api/releases) and set it in `modules/lennox/requirements.txt`.
- **No outside weather**: set the location on the page. If it is set, check that the device can reach the internet.

## Development

You need Go 1.26 or later, Node.js 22 or later, and pnpm. Build the frontend once first, because the Go server embeds it.

```sh
cd frontend
cp .env.example .env
pnpm install
pnpm run build
```

Then run the two in separate terminals, from the project folder:

```sh
cd backend && go run .
```

```sh
cd frontend && pnpm run dev
```

- App: http://localhost:5173
- API: http://localhost:9090/api/v1/now

The database is saved in `backend/data/`.

For sensor data, copy `backend/.env.example` to `backend/.env` and start a broker that only your computer can reach:

```sh
docker run --rm -p 127.0.0.1:1883:1883 -v "$PWD/mosquitto/mosquitto.conf":/mosquitto/config/mosquitto.conf:ro eclipse-mosquitto:2.1-alpine
```

Then start a module with its settings from step 4 as environment variables: `go run .` in `modules/qingping/`, or `python main.py` in `modules/lennox/` with Python 3.14 and its `requirements.txt` installed. You can also [send messages by hand](modules/README.md#write-a-module).

Run the tests:

```sh
cd backend && go test ./...
```

```sh
cd modules/qingping && go test ./...
```

```sh
cd modules/lennox && python -m unittest
```

## Demo

The [demo](https://iot-dashboard-demo.rayluna.workers.dev/) is the same page on a Cloudflare Worker. The Worker in [demo/](demo) answers the page like the Go server does, but calculates its readings from the time. The last 30 days are always full, and nothing is stored. The indoor readings are made up. The weather is real, and starts with New York.

To run it, you need Node.js 26 and pnpm:

```sh
cd frontend && pnpm install
cd ../demo && pnpm install
pnpm run dev
```

`pnpm test` runs its tests. **If you change the API of the Go server, change [demo/src/](demo/src) too.**

A push to `main` starts GitHub Actions, which run all the tests and builds and then deploy the demo. If a check fails, nothing is deployed. This needs a `production` environment in the repository's settings with:

| Name | Kind | Value |
|---|---|---|
| `CLOUDFLARE_API_TOKEN` | Secret | A token that can edit Workers |
| `CLOUDFLARE_ACCOUNT_ID` | Variable | Your Cloudflare account ID |

## Run without Docker

These older steps cover only the Go server and the page. For readings, you also need an MQTT broker and the modules, so Docker is much easier.

### Prerequisites

- Raspberry Pi
- Go 1.26 or later installed
- Node.js installed
- Pnpm installed
- Git installed

### Setup

#### 1. Clone the Repository

Clone the repository to your Raspberry Pi and navigate to the project directory:

```sh
git clone https://github.com/leon-luna-ray/iot_dashboard.git
cd ./backend
```

#### 2. Initialize Go Modules (if needed)

If project does not already have a `go.mod` file, initialize Go modules:

```sh
go mod init github.com/leon-luna-ray/iot_dashboard
```

#### 3. Build the frontend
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

#### 4. Add environment variables (if needed)
Add the needed environment variables for connecting to external APIs. Follow .env.example.

If you're connected to the Raspberry Pi via SSH you can create the file inside the project directory with nano.

```sh
nano .env
```

#### 5. Build the Go Application

Build the Go application and place the binary in the desired directory:

```sh
go build -o ./bin
```

#### 6. Create a Systemd Service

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

#### 7. Reload Systemd and Enable the Service

Reload systemd to recognize the new service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable iot_dashboard.service
```

#### 8. Start the Service

Start the service:

```sh
sudo systemctl start iot_dashboard.service
sudo systemctl status iot_dashboard.service
```


### Updates

To update the application with the latest changes from the main branch, follow these steps:

#### 1. Pull the Latest Changes

Navigate to the project directory and pull the latest changes from the main branch:

```sh
cd ./iot_dashboard
git pull origin main
```
#### 2. Build the frontend

Navigate to the frontend directory and rebuild the Vue.js application using pnpm:

```sh
cd frontend
pnpm install
pnpm run build
```

#### 3. Build the Go Application

Rebuild the Go application and place the binary in the desired directory:

```sh
cd ../backend
go mod tidy
go build -o ./bin
```

#### 4. Restart the Service

Restart the systemd service to apply the updates:

```sh
sudo systemctl restart iot_dashboard.service
```

#### 5. Check the Service Status

Ensure the service is running correctly:

```sh
sudo systemctl status iot_dashboard.service
```

### Management Commands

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
