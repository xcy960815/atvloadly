import unittest
from unittest.mock import AsyncMock, MagicMock, patch

import apple_tv


class RestartTests(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.device = MagicMock(udid="device-id", product_type="AppleTV14,1")
        self.diag = self.enterContext(patch.object(apple_tv, "DiagnosticsService"))

    async def test_requires_the_paired_target_apple_tv(self):
        for udid, product in [("another-device", "AppleTV14,1"), ("device-id", "iPhone17,1")]:
            self.device.udid, self.device.product_type = udid, product
            with self.assertRaises(ValueError):
                await apple_tv.run(self.device, "device-id")
        self.diag.assert_not_called()

    async def test_restart_keeps_the_existing_lockdown_and_remote_connections(self):
        usb = self.enterContext(patch.object(apple_tv, "create_using_usbmux", new_callable=AsyncMock))
        usb.return_value = MagicMock()
        usb.return_value.__aenter__.return_value = self.device
        await apple_tv.main("Lockdown", "device-id")
        usb.assert_awaited_once_with(serial="device-id", autopair=False)

        tunnel = self.enterContext(patch.object(apple_tv, "UserspaceRsdTunnel"))
        tunnel.return_value.__aenter__.return_value = self.device
        pair = self.enterContext(patch.object(apple_tv, "PlumePairing"))
        pair.return_value.connect = AsyncMock()
        await apple_tv.main("RPPairing", "device-id", "host", "1234", "record.plist")
        await tunnel.call_args.kwargs["provider_factory"]()
        pair.assert_called_once_with("device-id", "host", "1234", "record.plist")
        pair.return_value.connect.assert_awaited_once_with(autopair=False)
        self.assertEqual(self.diag.return_value.__aenter__.return_value.restart.await_count, 2)


if __name__ == "__main__":
    unittest.main()
