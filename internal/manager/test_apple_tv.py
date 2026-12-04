import signal
import unittest
from unittest.mock import AsyncMock, MagicMock, call, patch

import apple_tv


class AppleTVTests(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.device = MagicMock(udid="device-id", product_type="AppleTV14,1")
        self.diag = self.enterContext(patch.object(apple_tv, "DiagnosticsService"))
        self.installation = self.enterContext(patch.object(apple_tv, "InstallationProxyService"))
        self.proxy = self.installation.return_value.__aenter__.return_value
        self.bundle_id = "com.youku.YoukuTV"
        self.app = {
            "CFBundleIdentifier": self.bundle_id,
            "ApplicationType": "User",
            "Path": "/private/var/containers/Bundle/Application/U/YoukuTV.app",
        }
        self.proxy.lookup = AsyncMock(return_value={self.bundle_id: self.app})
        self.dvt = self.enterContext(patch.object(apple_tv, "DvtProvider"))
        control = self.enterContext(patch.object(apple_tv, "ProcessControl"))
        self.control = control.return_value.__aenter__.return_value
        self.control.launch = AsyncMock()
        self.control.signal = AsyncMock()
        info = self.enterContext(patch.object(apple_tv, "DeviceInfo"))
        self.info = info.return_value.__aenter__.return_value
        self.info.proclist = AsyncMock(return_value=[{
            "pid": 42, "realAppName": self.app["Path"] + "/YoukuTV",
        }])
        self.info.is_running_pid = AsyncMock(return_value=False)
        self.enterContext(patch.object(apple_tv.asyncio, "sleep", new_callable=AsyncMock))

    async def test_requires_the_paired_target_apple_tv(self):
        for action in ("restart", "prepare"):
            for udid, product in [("another-device", "AppleTV14,1"), ("device-id", "iPhone17,1")]:
                self.device.udid, self.device.product_type = udid, product
                with self.assertRaises(ValueError):
                    await apple_tv.run(self.device, "device-id", action, self.bundle_id)
        self.diag.assert_not_called()
        self.installation.assert_not_called()

    async def test_restart_keeps_the_existing_lockdown_and_remote_connections(self):
        usb = self.enterContext(patch.object(apple_tv, "create_using_usbmux", new_callable=AsyncMock))
        usb.return_value = MagicMock()
        usb.return_value.__aenter__.return_value = self.device
        await apple_tv.main("restart", "Lockdown", "device-id", "")
        usb.assert_awaited_once_with(serial="device-id", autopair=False)

        tunnel = self.enterContext(patch.object(apple_tv, "UserspaceRsdTunnel"))
        tunnel.return_value.__aenter__.return_value = self.device
        pair = self.enterContext(patch.object(apple_tv, "PlumePairing"))
        pair.return_value.connect = AsyncMock()
        await apple_tv.main("restart", "RPPairing", "device-id", "", "host", "1234", "record.plist")
        await tunnel.call_args.kwargs["provider_factory"]()
        pair.assert_called_once_with("device-id", "host", "1234", "record.plist")
        pair.return_value.connect.assert_awaited_once_with(autopair=False)
        self.assertEqual(self.diag.return_value.__aenter__.return_value.restart.await_count, 2)

    async def test_uninstalled_app_is_skipped(self):
        self.proxy.lookup.return_value = {}
        self.assertEqual(await apple_tv.prepare(self.device, self.bundle_id), "App is not installed")
        self.proxy.lookup.assert_awaited_once_with({
            "BundleIDs": [self.bundle_id],
            "ReturnAttributes": ["CFBundleIdentifier", "ApplicationType", "Path"],
        })
        self.dvt.assert_not_called()

    async def test_closes_only_the_app_and_its_extensions_after_launching_settings(self):
        self.info.proclist.return_value.extend([
            {"pid": 43, "realAppName": "/var/containers/Bundle/Application/U/YoukuTV.app/PlugIns/YoukuTVTopShelf.appex/YoukuTVTopShelf"},
            {"pid": 44, "realAppName": self.app["Path"] + ".bak/x"},
            {"pid": 45, "realAppName": "/usr/libexec/xyz"},
            {"pid": 1, "realAppName": self.app["Path"] + "/YoukuTV"},
        ])
        events = MagicMock()
        events.attach_mock(self.control.launch, "launch")
        events.attach_mock(self.info.proclist, "proclist")
        events.attach_mock(self.control.signal, "signal")
        self.assertEqual(await apple_tv.prepare(self.device, self.bundle_id), "Closed 2 app process(es)")
        self.assertEqual(events.mock_calls[:2], [call.launch("com.apple.TVSettings"), call.proclist()])
        self.assertCountEqual(self.control.signal.await_args_list, [
            call(42, signal.SIGTERM), call(43, signal.SIGTERM),
        ])

    async def test_escalates_to_sigkill(self):
        self.info.is_running_pid.side_effect = [True] * 10 + [False]
        self.assertEqual(await apple_tv.prepare(self.device, self.bundle_id), "Closed 1 app process(es)")
        self.assertEqual(self.control.signal.await_args_list, [
            call(42, signal.SIGTERM), call(42, signal.SIGKILL),
        ])

    async def test_requires_process_exit_confirmation(self):
        self.info.is_running_pid.return_value = True
        with self.assertRaises(RuntimeError):
            await apple_tv.prepare(self.device, self.bundle_id)
        self.assertEqual(self.control.signal.await_args_list, [
            call(42, signal.SIGTERM), call(42, signal.SIGKILL),
        ])

    async def test_requires_an_exact_user_application(self):
        for attribute, value in [("ApplicationType", "System"), ("CFBundleIdentifier", self.bundle_id + ".other")]:
            with self.subTest(attribute=attribute):
                app = dict(self.app, **{attribute: value})
                self.proxy.lookup.return_value = {self.bundle_id: app}
                with self.assertRaises(ValueError):
                    await apple_tv.prepare(self.device, self.bundle_id)
        self.dvt.assert_not_called()

    async def test_rejects_invalid_bundle_identifiers(self):
        for bundle_id in ("", "*", "com.youku.*", "com..youku", "com.youku/YoukuTV"):
            with self.subTest(bundle_id=bundle_id), self.assertRaises(ValueError):
                await apple_tv.prepare(self.device, bundle_id)
        self.installation.assert_not_called()


if __name__ == "__main__":
    unittest.main()
