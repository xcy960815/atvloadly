<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../preview/logo_dark.svg">
    <img width="500" src="../preview/logo.svg" alt="atvloadly">
  </picture>
</p>


<div align="center">

[![platform](https://img.shields.io/badge/platform-linux%20%7C%20openwrt-989898)](https://github.com/xcy960815/atvloadly/releases)
[![release](https://img.shields.io/github/v/release/xcy960815/atvloadly)](https://github.com/xcy960815/atvloadly/releases)
[![ghcr](https://img.shields.io/badge/ghcr-xcy960815%2Fatvloadly-2496ED)](https://github.com/xcy960815/atvloadly/pkgs/container/atvloadly)
[![license](https://img.shields.io/github/license/xcy960815/atvloadly)](https://github.com/xcy960815/atvloadly/blob/master/LICENSE)

</div>

<div align="center">

[English](../../README.md) | [Svenska](README_sv.md) | 中文 | [Српски (ћирилица)](README_sr.md) | [Srpski (latinica)](README_sr_Latn.md) | [Русский](README_ru.md) | [Tiếng Việt](README_vi.md)

</div>

atvloadly 是一个支持在 AppleTV 上侧载应用的 web 服务。底层通过使用 [PlumeImpactor](https://github.com/khcrysalis/PlumeImpactor) 实现侧载，并会自动刷新 App 以保证其长期可用性。服务通过 Docker 运行在 Linux/OpenWrt 上。


## 主要功能

* 支持在 Linux/OpenWrt 上通过 Docker 部署
* 支持 AppleTV 配对
* 支持自动刷新 app
* 支持跟踪 GitHub Releases / AltStore 源，手动或自动更新 app
* 支持同时使用多个 Apple ID 帐号
* 支持使用自有证书（P12 + 描述文件）签名，无需 Apple ID
* i18n 多语言支持
* 支持使用自定义 Bundle ID 安装应用（Apple ID 或 P12 均可），可与原应用共存

## 截图

<p align="center">
  <img width="600" src="../preview/home.png">
</p>
<p align="center">
  <img width="600" src="../preview/install.png">
</p>

在 Apple TV 的安装页面开启 **安装完成后重启 Apple TV**，即可为这台设备上的这个应用保存选择。以后完整安装或自动更新成功后，atvloadly 会等同一台电视的待安装任务结束，再重启一次。仅刷新描述文件时不会重启。重启会中断播放。重启期间新提交的安装会等待设备断线、安装服务重新可用；等待三分钟后会恢复常规连接检查。重启请求失败可在服务器日志中查看。

从本版本构建的 Docker 镜像已包含重启所需的客户端。在 Docker 以外独立运行服务时，需要在服务能找到的 Python 虚拟环境或系统解释器（macOS/Linux 的 `python3`，Windows 的 `python`）中安装 `pymobiledevice3==11.58.0`。客户端使用现有设备配对。

## 安装

### Docker（Linux/OpenWrt）

1. Linux/OpenWrt 宿主机需要安装 `avahi-deamon` 服务
   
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

2. 请参考下面的命令进行安装，记得修改下 mount 目录
   
   **Docker:**
   ```
   docker run --security-opt seccomp:unconfined -d --name=atvloadly --restart=always -p 5533:80 -v /path/to/mount/dir:/data -v /var/run/dbus:/var/run/dbus -v /var/run/avahi-daemon:/var/run/avahi-daemon ghcr.io/xcy960815/atvloadly:0.1.1
   ```
   
   宿主机的 `/var/run/dbus` 和`/var/run/avahi-daemon` 需要共享给 docker 容器使用

   假如你想使用 HOST 网络环境，想修改监听端口，可以给容器添加环境变量：

   ```
   SERVICE_PORT=5533
   ```

   **Docker Compose:**

   首次部署时，将以下两个文件下载到新目录。

   ```sh
   repo=https://raw.githubusercontent.com/xcy960815/atvloadly/codex/selfhost
   mkdir atvloadly && cd atvloadly && wget "$repo/docker-compose.yml" && wget "$repo/.env"
   ```

   每个 Linux amd64 版本的镜像同时发布版本号标签和 `latest` 标签。Compose 默认使用 `latest` 跟随新版本。要固定使用 0.1.1，在 `.env` 中设置 `ATVLOADLY_IMAGE=ghcr.io/xcy960815/atvloadly:0.1.1`。

   新部署的数据目录默认为 `/data/apps/atvloadly/data`。升级旧部署时，将 `.env` 中的 `DATA_DIR_PATH` 指向原数据目录（旧默认值为 `/etc/atvloadly`），即可继续使用已有的设备配对和应用记录。如果旧 Compose 服务名为 `atvloadly`，请在替换编排文件前，在原目录执行 `docker compose stop atvloadly` 释放端口。

   在部署目录中运行以下命令即可安装或更新。

   ```sh
   docker compose pull
   docker compose up -d
   ```

## 使用方法

### 前期准备 (非常重要‼️)

1. 专用的 Apple ID 安装帐号
> 免费或开发者帐号都可以（**为了安全考虑，请不要使用常用帐号安装！**)
2. 用于接收 2FA 验证码的手机
> atvloadly 需要授权才能正常使用（会虚拟为一台 MacBook），登陆时苹果会向你安装帐号的注册手机号或已登陆了安装帐号的设备发送 2FA 验证码，请及时授权验证。


### 操作流程

1. 打开 Apple TV 设置菜单，选择 `遥控器与设备 -> 遥控器App与设备`，进入配对模式
2. 打开 Web 管理页面，正常会显示可配对的 `AppleTV`
3. 点击 `AppleTV` 设备进入配对页面，并完成配对操作。
4. 配对成功后返回首页，将显示已连接的 `AppleTV` 
5. 点击已连接的 `AppleTV` 进入侧载安装页面，选择需要侧载的 IPA 文件并点击`安装`。

### 外部证书（P12）签名

如果你已有代码签名证书，可以导入其 `.p12` 文件（及其密码，密码可以为空）和匹配的 `.mobileprovision` 描述文件（安装到 AppleTV 时需要包含该 AppleTV UDID 的 **tvOS** 描述文件），然后在安装页面选择**外部证书**。此模式不会要求也不会使用任何 Apple ID。以此方式签名的 App 不会自动刷新：到期时间取证书与描述文件中较早的到期时间，使用相同的证书和描述文件重新安装不会延长该日期。替换描述文件（或使用新的签名身份）后，重新安装或更新 App 即可应用新的到期时间。这些 App 同样可以从源（GitHub Releases 或 AltStore）安装并跟踪该源，其更新使用同一签名身份签名。

私钥使用部署密钥文件加密存储（配置项 `signing.key_file`，默认 `/data/keys/signing-identity.key`），请将其与数据库一起备份。atvloadly 没有登录鉴权，请只在可信网络中使用。

[>> 外部证书使用说明（英文）](../external-certificate.md)

## 常见问题

1、免费帐号可以安装多少个应用

> 每个免费帐号最多注册 10 个 App，而且只能同时激活 3 个 App，安装超过 3 个后，会导致前面已安装的 App 变为不可用

2、找不到 AppleTV

> 1. 请关闭 VPN，并重启 AppleTV，重新进入配对模式，确保在[**工具**]菜单中能发现 `_remotepairing-manual-pairing._tcp` 类型的设备，并重新配对连接
>
> 2. 尝试重启 `avahi-daemon` 服务
>
> 3. Compose 已启用 `privileged: true`。如果使用 `docker run`，可尝试将 `--security-opt seccomp:unconfined` 改为 `--privileged`。

3、登陆苹果帐号失败

> 可能触发了苹果的风控，苹果对部分地区登录有限制。或者新建个帐号再试下。

4、IPA 安装后闪退

> 假如 IPA 需要 CloudKit 等权限，只有付费开发者帐号才能签名开通。atvloadly 侧载后会修改 IPA 的 `Bundle Identifier`，部分 IPA 也会限制导致闪退。

5、升级系统后安装失败

> 升级系统后需要重新配对，一般新出的系统都不支持，建议关闭系统自动更新

6、密码可以使用 App-specific password 吗，这样安全些

> 目前不支持

## API

- `/healthcheck`: 返回服务健康状态（200 表示运行正常，503 表示有 app 过期了）

- `/mcp`: MCP 服务接口，Streamable HTTP传输方式，可以接入 AI Agent 安装或刷新 app

## 推荐开源 App

[>> wiki](https://github.com/xcy960815/atvloadly/wiki/AppleTV-App)


## 如何开发编译

[>> wiki](https://github.com/xcy960815/atvloadly/wiki/How-to-build)

## 致谢

[Impactor](https://github.com/claration/Impactor)：侧载核心

[idevice](https://github.com/jkcoxson/idevice)：纯 Rust 实现的 libimobiledevice

[usbmuxd2](https://github.com/tihmstar/usbmuxd2)：Linux 上的 usbmuxd 实现

[frida-core:](https://github.com/frida/frida-core): 远程配对连接参考

## 免责声明

* 本软件仅供学习交流使用，作者不对用户因使用本软件造成的安全风险或损失承担任何法律责任；
* 在使用本软件之前，你应了解并承担相应的风险，包括但不限于账号被冻结等，与本软件无关；
