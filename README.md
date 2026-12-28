# Toss

  <div align="center">
    <img src="https://github.com/snyype/toss/blob/main/Toss.png" alt="Toss by Snype" width="500"/>
</div>

**Toss** is a lightweight command-line tool designed to simplify file sharing over a local network. With Toss, you can quickly make files available for download from any device on the same network for a specified duration.

## Features

- **Instant Sharing**: Easily share files with others using a simple command.
- **Time-Limited Access**: Control how long the shared file remains accessible.
- **Folders**: Share a whole folder; Toss zips it for you after asking.
- **Pull**: Download from another Toss with `toss pull <link>`: parallel connections, automatic retry on dropped connections, progress and resume.
- **User-Friendly**: Minimal setup and straightforward usage.

## Installation

**macOS / Linux / Git Bash:**

```
curl -o- https://raw.githubusercontent.com/snyype/toss/main/install.sh | bash
```

**Windows PowerShell:**

```
irm https://raw.githubusercontent.com/snyype/toss/main/install.ps1 | iex
```

**Windows cmd:**

```
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/snyype/toss/main/install.ps1 | iex"
```

On Windows, Toss is installed to `C:\toss` and added to your user PATH (no admin needed).

# Usage
Run the command with the desired file and an optional duration:

<div>
    <img src="https://github.com/snyype/toss/blob/main/toss-terminal.png" alt="Toss in terminal" width="500"/>
</div>

```
toss -t 300 myfile.txt      # share for 300 seconds (5 minutes)
toss myfile.txt -t 60       # flags can also go after the file
toss -p 9000 myfile.txt     # use a different port (falls back to 28080-28089 if busy)
toss myfolder               # share a folder: asks, then zips it as myfolder.zip
toss -y myfolder            # zip and share without asking
```

When you share a folder, Toss zips it into a `temp` folder inside the Toss install directory (e.g. `C:\toss\temp` or `~/.local/bin/temp`) and deletes the zip when Toss exits. If Toss is killed before it can clean up, the next run removes the leftover. Your original folder is never modified.

Toss prints a download link. On another device that has Toss, copy the green line:
```
toss pull http://<your-ip>:28080/<hostname>/download/myfile.txt     # `toss stream <link>` does the same
```
The file is saved to a `downloads` folder inside the Toss install directory (e.g. `C:\toss\downloads`), and the full path is printed when it finishes. If a file with that name is already there, the new one is saved as `myfile (1).txt`. If the download is interrupted (or you press Ctrl+C), run the same command again to resume.

`toss pull` downloads over 4 connections at once (change it with `-c`, e.g. `toss pull -c 8 <link>`, or `-c 1` for a single stream), which is usually faster on Wi-Fi and busy networks. Dropped connections are retried automatically, so a flaky link only slows the download down instead of stopping it.

Without Toss on the other device:
```
curl -o myfile.txt http://<your-ip>:28080/<hostname>/download/myfile.txt
curl -C - -o myfile.txt http://<your-ip>:28080/<hostname>/download/myfile.txt   # resume an interrupted download
```
Or just open the link in a browser. Files are streamed from disk, so large files work without using extra memory, and downloads already in progress are allowed to finish when the link expires.

If the printed address is not reachable (VPN, multiple network adapters), Toss also lists your other addresses to try. On Windows, allow `toss.exe` through the firewall when prompted.

## Ports and firewall
Toss uses the first free port from **28080 to 28089**, so the port normally stays the same between runs and several shares can run at once. Only if all ten are busy does it pick a random one.

On Linux, if `ufw` or `firewalld` is on, `install.sh` asks for your sudo password and opens those ports to private (LAN) addresses only. Links have no password, so anyone on the network with the link can download the file. To install without touching the firewall:
```
curl -o- https://raw.githubusercontent.com/snyype/toss/main/install.sh | TOSS_NO_FIREWALL=1 bash
```
`toss update` does not change the firewall; run the installer once if you are updating from 2.3.1 or older. To undo it on ufw:
```
for n in 10.0.0.0/8 172.16.0.0/12 192.168.0.0/16; do sudo ufw delete allow from $n to any app Toss; done
sudo rm /etc/ufw/applications.d/toss
```

While sharing, Toss shows a live view refreshed every 3 seconds: each client's IP and machine name, the app downloading (curl, Chrome, ...), progress, current speed, elapsed time and ETA, plus total speed and open connections. Use `-q` to hide it. Large files (several GB) are fine.

# Logs
Every share and download is recorded in a `logs` folder inside the Toss install directory (e.g. `C:\toss\logs` or `~/.local/bin/logs`).

```
toss logs            # show the 20 most recent entries
toss logs -n 50      # show more
toss logs -path      # print the log file location
toss logs -clear     # delete the history
```

# Updating
```
toss update          # check GitHub for a newer release and ask before installing
toss update -check   # only check, don't install
toss update -y       # install without asking
```
The new version is downloaded, checked to make sure it runs, and only then swapped in, so a failed download leaves your current install untouched.

# Releasing
Releases and the website are automated by `.github/workflows/release.yml`. On every merge to `main`:

1. The code is checked (gofmt, `go vet` for Linux, macOS and Windows).
2. `docs/` is deployed to GitHub Pages.
3. If the `version` in `main.go` has no release yet, binaries are built for Windows, Linux and macOS (amd64 + arm64), the Windows icon/version info is regenerated, and a combined `v<version>` release (marked latest, with `toss-<os>-<arch>` binaries that `install.sh` and `install.ps1` download) plus `win-<version>`, `linux-<version>` and `darwin-<version>` releases (used by `toss update`) are published with notes from the commit messages.

So to ship a new version: bump `var version = "x.y.z"` in `main.go` and merge to `main`. `toss update`, `install.sh` and `install.ps1` pick it up automatically.

One-time setup: in the repo go to **Settings → Pages** and set **Source** to **GitHub Actions**.

# Building locally
```
go build -o toss .            # Linux / macOS
go build -o toss.exe .        # Windows (icon and version info come from the rsrc_windows_*.syso files)
```

# License
This project is licensed under the MIT License. See the LICENSE file for details.

# Contribution
Contributions are welcome! Feel free to open issues or submit pull requests.

# Contact
For questions, please open an issue on the GitHub repository.
