# Apple TV 覆盖安装卡在上传 100%：Top Shelf 扩展占用

本文记录 0.1.6 修复的问题、根因、实现与真机验证结果。

## 1. 现象

在 Apple TV 4K（`AppleTV14,1`，tvOS 18.2.1，RPPairing 配对）上覆盖安装带 Top Shelf 扩展的应用（如优酷 `YoukuTV.app/PlugIns/YoukuTVTopShelf.appex`，保留扩展）时，`plumesign` 停在 `AFC upload progress: 100%`，12 分钟到 1 小时后才因屏保或超时结束。

0.1.5 在安装前先重启 Apple TV，实测重启成功、约 39 秒后开始安装，但仍然卡住。

## 2. 根因

- 卡住时 tvOS 报 `PlugInKit Code=14 "plugins are busy"` 与 `RBSRequestErrorDomain Code=5 "Error acquiring hold on plugins"`。
- 应用图标在主屏幕第一排时，桌面进程 `HeadBoard` 会拉起并持有它的 Top Shelf 扩展。重启后电视回到主屏幕，`HeadBoard` 1 秒内重新持有扩展，所以安装前重启无效。
- 覆盖安装完成后，`PlugInKit` 可能仍缓存旧安装目录的扩展（`PlugInKit Code=4 "no such plugin (uuid not found)"`，桌面海报空白），需要重启一次电视刷新。

## 3. 实现

开关仍只有 `restart_after_install`。开启后，Apple TV 上的完整侧载（手动或自动更新、重新安装、安装页安装，Apple ID 与外部证书均适用）按以下顺序执行；`--refresh` 两步都不做。

1. **安装前清场**（`service.PrepareAppleTVForInstall` → `manager.PrepareAppleTVForInstall` → `apple_tv.py prepare`）：
   - Go 侧推导要安装的主 Bundle ID：有自定义标识用自定义标识；外部证书用 IPA 的 Bundle ID（与签名方案的 `signed_main_bundle_id` 一致）；Apple ID 用清洗后的 IPA Bundle ID 加 `.` 和团队 ID（与 plumesign 规则一致）。
   - RPPairing 设备先执行 `plumesign mount` 挂载开发者磁盘映像（tvOS 每次重启都会卸载；已挂载时 plumesign 直接跳过）。
   - Python 侧用 `InstallationProxyService.lookup` 精确查询该 Bundle ID，要求 `ApplicationType == "User"`，取出安装路径 `Path`；未安装直接返回。
   - 经 DVT 启动系统设置 `com.apple.TVSettings`，把 `HeadBoard` 和应用切到后台，等待 1 秒。
   - 用 `DeviceInfo.proclist()` 的 `realAppName` 匹配 `<Path>/` 前缀，覆盖主 App 和全部 `.appex` 扩展。两边先去掉 `/private` 前缀再比较：实测同一应用的扩展路径带 `/private`、主 App 不带。
   - 先发 `SIGTERM`，2 秒内未退出再发 `SIGKILL`，并确认全部退出。
   - 清场失败不中止安装，原因写入服务器日志、任务日志（`/apps/:id/log` 末尾）和安装页 WebSocket 输出。
2. **安装**：直接运行 `plumesign`。
3. **安装后重启**：沿用 `BeginDeviceInstall` 与 `RestartAppleTV`，等同一台电视的队列结束后重启一次。

## 4. 真机验证（2026-12-04，客厅 Apple TV，0.1.6）

| | 优酷开着 | 停在主屏幕 |
| --- | --- | --- |
| 安装前运行的优酷进程 | 主 App + Top Shelf 扩展 | 仅 Top Shelf 扩展（`HeadBoard` 拉起） |
| 清场结果 | `Closed 2 app process(es)` | `Closed 1 app process(es)` |
| 开始 → 清场完成 | 7 秒 | 6 秒 |
| 上传 100% → `Installation complete!` | 3 秒 | 2 秒 |
| 请求重启 → 设备恢复可连接 | 27 秒 | 28 秒 |

重启后 `HeadBoard` 拉起的是新安装目录里的 Top Shelf 扩展。

## 5. 本地测试 Python 客户端

`apple_tv.py` 依赖 `pymobiledevice3==11.58.0`（Docker 镜像内置，Python 3.13）。系统 `python3` 未安装该库时，先建立虚拟环境再运行单元测试：

```bash
uv venv --python 3.13 ~/.cache/atvloadly-venv
uv pip install --python ~/.cache/atvloadly-venv/bin/python pymobiledevice3==11.58.0
~/.cache/atvloadly-venv/bin/python -m unittest discover -s internal/manager -p 'test_*.py'
```
