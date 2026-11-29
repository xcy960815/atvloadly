"""Operate on one Apple TV over the installer's existing paired connection."""

import asyncio
import plistlib
import re
import signal
import sys
from pathlib import Path

from pymobiledevice3.lockdown import create_using_usbmux
from pymobiledevice3.remote.tunnel_service import RemotePairingTunnelService
from pymobiledevice3.remote.userspace_tunnel import TunnelProvider, UserspaceRsdTunnel
from pymobiledevice3.services.diagnostics import DiagnosticsService
from pymobiledevice3.services.dvt.instruments.dvt_provider import DvtProvider
from pymobiledevice3.services.dvt.instruments.process_control import ProcessControl
from pymobiledevice3.services.installation_proxy import InstallationProxyService


class PlumePairing(RemotePairingTunnelService):
    """Read the host identity in Plume's plist format without copying keys to disk."""

    def __init__(self, udid, host, port, path):
        super().__init__(udid, host, int(port))
        with Path(path).open("rb") as stream:
            saved = plistlib.load(stream)
        self.record = {"private_key": saved["private_key"], "host_identifier": saved["identifier"]}

    @property
    def pair_record(self):
        return self.record


async def quit_app(device, bundle_id):
    if not re.fullmatch(r"[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*", bundle_id):
        raise ValueError("An exact application bundle identifier is required")

    async with InstallationProxyService(device) as proxy:
        apps = await proxy.lookup({
            "BundleIDs": [bundle_id],
            "ReturnAttributes": ["CFBundleIdentifier", "ApplicationType"],
        })
    if apps is None:
        raise RuntimeError("Apple TV did not return the installed application lookup")
    app = apps.get(bundle_id)
    if app is None:
        return "App is not installed"
    if app.get("CFBundleIdentifier") != bundle_id or app.get("ApplicationType") != "User":
        raise ValueError("Only an exactly matching user-installed application can be closed")

    async with DvtProvider(device) as dvt, ProcessControl(dvt) as control:
        pid = await control.process_identifier_for_bundle_identifier(bundle_id)
        if pid == 0:
            return "App is not running"
        if not isinstance(pid, int) or pid <= 1:
            raise RuntimeError("Apple TV returned an invalid application process identifier")

        for sig in (signal.SIGTERM, signal.SIGKILL):
            try:
                await control.signal(pid, sig)
            except Exception:
                # The app may have exited between the PID lookup and the signal.
                if await control.process_identifier_for_bundle_identifier(bundle_id) == 0:
                    return "App exited"
                raise
            for _ in range(10):
                await asyncio.sleep(0.2)
                current = await control.process_identifier_for_bundle_identifier(bundle_id)
                if current == 0:
                    return "App exited"
                if current != pid:
                    raise RuntimeError("The app process changed while waiting for it to exit")
        raise RuntimeError("Apple TV did not confirm the app exited")


async def run(device, udid, action, bundle_id):
    if device.udid != udid or not (device.product_type or "").startswith("AppleTV"):
        raise ValueError("The connected device does not match the target Apple TV")
    if action == "restart":
        async with DiagnosticsService(device) as diagnostics:
            await diagnostics.restart()
    elif action == "quit":
        print(await quit_app(device, bundle_id))
    else:
        raise ValueError("Unsupported Apple TV action")


async def main(action, connection, udid, bundle_id, *endpoint):
    if connection == "Lockdown":
        async with await create_using_usbmux(serial=udid, autopair=False) as device:
            await run(device, udid, action, bundle_id)
    elif connection == "RPPairing":
        async def connect():
            service = PlumePairing(udid, *endpoint)
            await service.connect(autopair=False)
            return TunnelProvider(service)

        async with UserspaceRsdTunnel(provider_factory=connect) as device:
            await run(device, udid, action, bundle_id)
    else:
        raise ValueError("Unsupported device connection")


if __name__ == "__main__":
    try:
        asyncio.run(main(*sys.argv[1:]))
    except Exception as exc:
        sys.exit(f"{type(exc).__name__}: {exc}")
