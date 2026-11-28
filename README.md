<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/preview/logo_dark.svg">
    <img width="500" src="./docs/preview/logo.svg" alt="atvloadly">
  </picture>
</p>


<div align="center">

[![platform](https://img.shields.io/badge/platform-linux%20%7C%20openwrt-989898)](https://github.com/xcy960815/atvloadly/releases)
[![release](https://img.shields.io/github/v/release/xcy960815/atvloadly)](https://github.com/xcy960815/atvloadly/releases)
[![ghcr](https://img.shields.io/badge/ghcr-xcy960815%2Fatvloadly-2496ED)](https://github.com/xcy960815/atvloadly/pkgs/container/atvloadly)
[![license](https://img.shields.io/github/license/xcy960815/atvloadly)](https://github.com/xcy960815/atvloadly/blob/master/LICENSE)

</div>

<div align="center">

English | [Svenska](docs/readme/README_sv.md) | [中文](docs/readme/README_cn.md) | [Српски (ћирилица)](docs/readme/README_sr.md) | [Srpski (latinica)](docs/readme/README_sr_Latn.md) | [Русский](docs/readme/README_ru.md) | [Tiếng Việt](docs/readme/README_vi.md)

</div>

atvloadly is a web service that supports sideloading app on Apple TV. It uses [Impactor](https://github.com/claration/Impactor) as the underlying technology for sideloading and automatically refreshes the app to ensure its long-term availability. It runs as a Docker service on Linux/OpenWrt.

This fork includes an optional per-app Apple TV restart after a full installation or source update. Enable the restart switch on the installation form for the apps that need it. Profile refreshes leave the TV running.

To publish a new image, push a three-part numeric tag such as `0.1.1` on the maintenance branch. The Self-hosted Docker image workflow tests the code and pushes the Linux amd64 image to `ghcr.io/xcy960815/atvloadly`.

## Features

* Runs in Docker on Linux/OpenWrt
* Supports AppleTV pairing
* Supports automatic app refresh
* Supports tracking GitHub releases / AltStore sources, with manual or automatic app updates
* Supports use of multiple Apple ID accounts
* Supports signing with your own certificate (P12 + provisioning profile), without an Apple ID
* I18n support
* Supports installing an app under a custom bundle identifier (Apple ID or P12), next to the original app

## Screenshots

<p align="center">
  <img width="600" src="./docs/preview/home_en.png">
</p>
<p align="center">
  <img width="600" src="./docs/preview/install_en.png">
</p>

To restart an Apple TV after sideloading, enable **Restart Apple TV after installation** on the app’s install form. The choice is saved with that app on that device and applies to reinstalls and background updates. The server waits for queued installs on the same TV to finish and requests one restart when a full installation with this option enabled succeeded. Profile-only refreshes do not trigger a restart. A restart interrupts playback. Installs submitted during a restart wait for the device to disconnect and its installation service to become reachable again. After three minutes they resume with the usual connectivity checks. Restart errors appear in the server log and leave the installation result intact.

Docker images built from this version include the device client. When running the server outside Docker, this optional feature requires Python with `pymobiledevice3==11.58.0` installed in a virtual environment or system interpreter on the server's PATH (`python3` on macOS/Linux, `python` on Windows). The client uses the existing device pairing.

## Installation

### Docker (Linux/OpenWrt)

1. The Linux/OpenWrt host needs to install `avahi-daemon`.
   
   **OpenWrt：**
   ```
   opkg install avahi-dbus-daemon
   /etc/init.d/avahi-daemon start
   ```
   
   **Ubuntu:**
   ```
   sudo apt-get -y install avahi-daemon
   sudo systemctl restart avahi-daemon
   ```

2. Please refer to the following command for installation, remember to modify the mount directory.
   
   **Docker:**
   ```
   docker run --security-opt seccomp:unconfined -d --name=atvloadly --restart=always -p 5533:80 -v /path/to/mount/dir:/data -v /var/run/dbus:/var/run/dbus -v /var/run/avahi-daemon:/var/run/avahi-daemon ghcr.io/xcy960815/atvloadly:0.1.1
   ```

   The `/var/run/dbus` and `/var/run/avahi-daemon` of the host machine need to be shared with the docker container for use.

   If you want to use the HOST network and want to modify the listening port, you can add environment variables to container:

   ```
   SERVICE_PORT=5533
   ```

   **Docker Compose:**

   For a new deployment, download both files into a new directory.

   ```sh
   repo=https://raw.githubusercontent.com/xcy960815/atvloadly/codex/selfhost
   mkdir atvloadly && cd atvloadly && wget "$repo/docker-compose.yml" && wget "$repo/.env"
   ```

   Each Linux amd64 release has two image tags, its version and `latest`. Compose defaults to `latest`, which follows new releases. To pin version 0.1.1, set `ATVLOADLY_IMAGE=ghcr.io/xcy960815/atvloadly:0.1.1` in `.env`.

   New deployments store data in `/data/apps/atvloadly/data`. When upgrading, set `DATA_DIR_PATH` in `.env` to your existing data directory (previously `/etc/atvloadly` by default) to reuse paired devices and apps. If migrating from the old Compose service named `atvloadly`, run `docker compose stop atvloadly` in its directory before replacing the Compose file to free the host port.

   Run these commands from the deployment directory to install or update.

   ```sh
   docker compose pull
   docker compose up -d
   ```

## Getting Started

### Preparation (very important‼️)

1. A burned account
> Dedicated Apple ID installation account, both free or developer accounts are acceptable (**For security reasons, avoid using commonly used accounts. Instead, create a burned account for installation!**)
> A free Apple ID allows only a few signing certificates, shared by every sideloading tool that uses the account. When atvloadly cannot create one because the account is full, it never revokes a certificate on its own: the install page asks which certificate, if any, may be revoked.
2. A phone to 2FA Verification
> atvloadly needs to be authorized as a trusted device (it will be virtualized as a MacBook). When logging in, Apple will send a 2FA verification code to the registered phone number of your account or to a device that has already logged in with the installation account. Please authorize and verify promptly.

### Operation process

1. Open the Apple TV settings menu, select `Remote and Devices -> Remote App and Devices`, enter pairing mode.
2. Open the web management page, normally it will display the pairable `AppleTV`.
3. Click on the `AppleTV` device to enter the pairing page and complete the pairing operation.
4. After successful pairing, return to the home page, where the connected `AppleTV` will be displayed.
5. Click on the connected `AppleTV` to enter the sideload installation page, select the IPA file that needs to be sideloaded, and click `Install`.

### External certificate (P12) signing

If you already own a code signing certificate, you can import its `.p12` (with its password, which may be empty) and a matching `.mobileprovision` profile (a **tvOS** profile listing the Apple TV UDID for an Apple TV), then choose **External certificate** on the install page. No Apple ID is asked for or used. Apps signed this way are not refreshed automatically: they expire at the earlier of the certificate and profile expiries, and reinstalling with the same certificate and profile does not extend that date. After replacing the profile (or with a new identity), reinstall or update the app to apply the new expiry. They can be installed from and track a source (GitHub releases or AltStore), their updates being signed with the same identity.

The private keys are stored encrypted with a deployment key file (`signing.key_file`, default `/data/keys/signing-identity.key`): back it up together with the database. atvloadly has no authentication, so keep it on a trusted network.

[>> External certificate guide](./docs/external-certificate.md)

## FAQ

1. How many apps can be installed with a free account?

> Each free Apple ID can register up to 10 apps and activate up to 3 apps simultaneously. Installing more than 3 will cause previously installed apps to become unavailable.

2. Unable to find AppleTV

> 1. Please turn off the VPN, restart the AppleTV, re-enter pairing mode, make sure **[Tool]** can detect devices of the `_remotepairing-manual-pairing._tcp` type, and pair again.
>
> 2. Try restarting the `avahi-daemon` service.
>
> 3. Compose already uses `privileged: true`. With `docker run`, try replacing `--security-opt seccomp:unconfined` with `--privileged`.

3. Failed to log in to Apple account

> This may have triggered Apple's risk control. Apple has login restrictions for certain regions. Alternatively, try creating a new account.

4. IPA crashes after installation

> If the IPA requires permissions such as CloudKit, only paid developer accounts can sign and enable them. After sideloading with atvloadly, the IPA's `Bundle Identifier` will be modified, and some IPAs may restrict this, causing crashes.

5. Installation failure after system upgrade.

> After upgrading the system, re-pairing is required. Generally, newly released systems are not supported. It is recommended to disable automatic system updates.

6. Can App-specific passwords be used for passwords? Is it more secure this way?

> Currently does not support it.

## API

- `/healthcheck`: Return service health status (200 indicates normal, 503 indicates that an app has expired).

- `/mcp`: MCP service api, streamable http transport, can connect to AI Agent to install or refresh apps.


## How to build

[>> wiki](https://github.com/xcy960815/atvloadly/wiki/How-to-build)

## Credits

[Impactor](https://github.com/claration/Impactor): the sideload core

[idevice](https://github.com/jkcoxson/idevice): libimobiledevice in pure Rust

[usbmuxd2](https://github.com/tihmstar/usbmuxd2): usbmuxd implementation for linux

[frida-core:](https://github.com/frida/frida-core): remote pairing connection reference

## Disclaimer

* This software is only for learning and communication purposes. The author does not assume any legal responsibility for the security risks or losses caused by the use of this software.
* Before using this software, you should understand and bear corresponding risks, including but not limited to account freezing, which are unrelated to this software.
