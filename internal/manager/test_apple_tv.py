import signal
import unittest
from unittest.mock import AsyncMock, MagicMock, Mock, patch

import apple_tv


class QuitAppTests(unittest.IsolatedAsyncioTestCase):
    bundle_id = "com.example.Video.TEAM"

    def setUp(self):
        self.device = Mock(udid="device-id", product_type="AppleTV14,1")
        proxy = self.enterContext(patch.object(apple_tv, "InstallationProxyService"))
        self.lookup = proxy.return_value.__aenter__.return_value.lookup
        self.app = {"CFBundleIdentifier": self.bundle_id, "ApplicationType": "User"}
        self.lookup.return_value = {self.bundle_id: self.app}
        self.dvt = self.enterContext(patch.object(apple_tv, "DvtProvider"))
        ctl = self.enterContext(patch.object(apple_tv, "ProcessControl"))
        self.control = ctl.return_value.__aenter__.return_value
        self.pid = self.control.process_identifier_for_bundle_identifier
        self.enterContext(patch.object(apple_tv.asyncio, "sleep", new_callable=AsyncMock))

    async def test_requires_the_paired_target_apple_tv(self):
        for udid, product in [("another-device", "AppleTV14,1"), ("device-id", "iPhone17,1")]:
            self.device.product_type = product
            with self.assertRaises(ValueError):
                await apple_tv.run(self.device, udid, "quit", self.bundle_id)
        self.lookup.assert_not_awaited()

    async def test_restart_keeps_the_existing_lockdown_and_remote_connections(self):
        usb = self.enterContext(patch.object(apple_tv, "create_using_usbmux", new_callable=AsyncMock))
        usb.return_value = MagicMock()
        usb.return_value.__aenter__.return_value = self.device
        diag = self.enterContext(patch.object(apple_tv, "DiagnosticsService"))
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
        self.assertEqual(diag.return_value.__aenter__.return_value.restart.await_count, 2)

    async def test_refuses_wildcards_empty_and_non_user_apps(self):
        for invalid in ["", "*", "com.example.*"]:
            with self.assertRaises(ValueError):
                await apple_tv.quit_app(self.device, invalid)
        self.lookup.assert_not_awaited()
        for field, value in [("ApplicationType", "System"), ("CFBundleIdentifier", "com.example.Other")]:
            self.lookup.return_value = {self.bundle_id: {**self.app, field: value}}
            with self.assertRaises(ValueError):
                await apple_tv.quit_app(self.device, self.bundle_id)
        self.dvt.assert_not_called()

    async def test_distinguishes_absent_app_and_unavailable_lookup(self):
        self.lookup.return_value = {self.bundle_id + ".TopShelf": self.app}
        self.assertEqual(await apple_tv.quit_app(self.device, self.bundle_id), "App is not installed")
        self.lookup.return_value = None
        with self.assertRaises(RuntimeError):
            await apple_tv.quit_app(self.device, self.bundle_id)
        self.dvt.assert_not_called()

    async def test_does_not_signal_a_stopped_app(self):
        self.pid.return_value = 0
        self.assertEqual(await apple_tv.quit_app(self.device, self.bundle_id), "App is not running")
        self.pid.assert_awaited_once_with(self.bundle_id)
        self.control.signal.assert_not_awaited()

    async def test_stops_with_term_when_possible(self):
        self.pid.side_effect = [255, 0]
        self.assertEqual(await apple_tv.quit_app(self.device, self.bundle_id), "App exited")
        self.control.signal.assert_awaited_once_with(255, signal.SIGTERM)

    async def test_confirmed_exit_when_process_disappears_before_signal(self):
        self.pid.side_effect = [255, 0]
        self.control.signal.side_effect = OSError("process disappeared")
        self.assertEqual(await apple_tv.quit_app(self.device, self.bundle_id), "App exited")

    async def test_never_signals_a_replacement_pid(self):
        self.pid.side_effect = [255, 256]
        with self.assertRaisesRegex(RuntimeError, "process changed"):
            await apple_tv.quit_app(self.device, self.bundle_id)
        self.control.signal.assert_awaited_once_with(255, signal.SIGTERM)

    async def test_escalates_only_against_same_pid_and_checks_exit(self):
        self.pid.return_value = 255
        with self.assertRaisesRegex(RuntimeError, "did not confirm"):
            await apple_tv.quit_app(self.device, self.bundle_id)
        self.assertEqual(
            [call.args for call in self.control.signal.await_args_list],
            [(255, signal.SIGTERM), (255, signal.SIGKILL)],
        )


if __name__ == "__main__":
    unittest.main()
