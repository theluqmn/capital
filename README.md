# Capital

[Features](#features) | [Deployment](#deployment) | [Technicalities](#technicalities) | [Notes](#notes)

A no nonsense server management system for those who wants to deploy.

<img width="1701" height="996" alt="image" src="https://github.com/user-attachments/assets/ae21919f-41e4-4869-ab85-29bf855fb867" />

> [!NOTE]
> If you are the Embassy person responsible for reviewing this project, please note the following details:
> - Please reach out to me for the login credentials if you need it
> - Terminals and Files page are not yet implemented
> - There's an issue with websockets for the overview charts, I wanted to ship before New Year hence decided to just leave it for now and do an update later instead

## Features

- **Secure**: Capital's APIs are only designed to work for authenticated dashboards, which requires login credentials.
- **Cool Overview**: There's a cool overview page where you can see your system info, programs that are running, and your resource consumption.
- **Programs**: Your projects live as programs, where you simply set the directory of your project, the command to run, and even choose to have it run on Capital startup!
- **Tasks**: Run scripts on demand, when Capital starts up, or before one of your Program starts!

## Deployment

Below are the deployment instructions for Capital.

### The Easy Way

This is the one you want to follow if you just want to try it out.

1. Clone the repository.
2. Run `go mod tidy` to install all necessary packages.
3. Run `go build .` to build an executable
4. Create a `/data` subdirectory (for the SQLite databases)
4. Run `./main -admin-create -username {username} -password {password}`, which creates the initial admin account.
5. Run `./main` (or `./main.exe`, whatever your OS format is) - this will run Capital and the dashboard is now accessible at port `localhost:64/capital/` by default.

### The Real Way (Linux)

Follow these steps if you actually want to run Capital on your Linux system (VPS, whatever).

1. Follow steps on the The Easy Way
2. Run `chmod +x {your pwd}/main` to create the executable
3. Create a systemd service at `/etc/systemd/system/capital.service` with the following (replace whatever necessary according to your machine):

```toml
[Unit]
Description=Capital System
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
WorkingDirectory=/root/capital
Environment="COOKIE_SECURE=true"
ExecStart=/root/capital/main
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

4. Run `systemctl daemon-reload`, then `systemctl enable --now capital.service` to reload systemctl and enable capital service.
5. Verify if Capital is running using the `systemctl status capital.service --no-pager` command.
6. Check `localhost:64/capital/` and you should see the login page.

Optionally, you can use Caddy to do reverse proxy to port 64 so that you can have Capital accessible anywhere.

## Technicalities

- Languages: Go, HTML, JS
- Libraries: [Go Echo](https://echo.labstack.com/), [Gorilla](https://gorilla.github.io/), [gopsutil](https://github.com/shirou/gopsutil), [Tailwind CSS](https://tailwindcss.com), [modernc SQLite](https://pkg.go.dev/modernc.org/sqlite), 
- Deployment server: [Hack Club Nest](https://hackclub.app)

## Notes

- My first Hack Club ship since forever, my first project after finishing high school!
- I learned a lot of new things in this project, as well as faced some difficulties because of the transition to Echo v5.
- This project is licensed under the [GNU GPL 2.0 License](raw.githubusercontent.com/theluqmn/capital/refs/heads/main/LICENSE).
