import asyncio
import tempfile
import time
import unittest
from types import SimpleNamespace
from unittest.mock import AsyncMock, patch

from lennoxs30api import S30Exception

from main import STALE_AFTER, Thermostat, describe, load_app_id, login_rejected


def make_zone(**values):
    base = dict(temperature=70, humidity=41, temperatureStatus="good", humidityStatus="good", hsp=68, csp=76, sp=72, systemMode="heat", tempOperation="heating", is_zone_disabled=False)
    zone = SimpleNamespace(**{**base, **values})
    zone.is_zone_active = lambda: zone.temperature is not None
    return zone


def make_thermostat(zone, status="online"):
    system = SimpleNamespace(cloud_status=status, single_setpoint_mode=False, zone_list=[zone], config_complete=lambda: True)
    thermostat = Thermostat(SimpleNamespace(system_list=[system]))
    thermostat.last_contact = time.monotonic()
    return thermostat


class DescribeTest(unittest.TestCase):
    def check(self, mode, single, heat, cool):
        got = describe(make_zone(systemMode=mode), single)
        for key, want in (("heatTo", heat), ("coolTo", cool)):
            if want is None:
                self.assertIsNone(got[key], mode)
            else:
                self.assertAlmostEqual(got[key] * 9 / 5 + 32, want, msg=mode)

    def test_targets(self):
        self.check("heat", False, 68, None)
        self.check("emergency heat", False, 68, None)
        self.check("cool", False, None, 76)
        self.check("heat and cool", False, 68, 76)
        self.check("off", False, None, None)

    def test_single_setpoint(self):
        self.check("heat", True, 72, None)
        self.check("heat and cool", True, 72, 72)
        self.check("off", True, None, None)

    def test_failed_sensor_has_no_value(self):
        got = describe(make_zone(humidityStatus="error"), False)
        self.assertIsNone(got["humidity"])
        self.assertAlmostEqual(got["temperature"], 21.11, places=2)


class StateTest(unittest.TestCase):
    def test_not_configured(self):
        self.assertEqual(Thermostat(None).state(), {"configured": False, "online": False})

    def test_online(self):
        got = make_thermostat(make_zone()).state()
        self.assertTrue(got["online"])
        self.assertEqual(got["running"], "heating")

    def test_offline_hides_old_values(self):
        offline = {"configured": True, "online": False}
        self.assertEqual(make_thermostat(make_zone(), "offline").state(), offline)
        self.assertEqual(make_thermostat(make_zone(temperature=None)).state(), offline)
        stale = make_thermostat(make_zone())
        stale.last_contact -= STALE_AFTER + 1
        self.assertEqual(stale.state(), offline)


class LoginTest(unittest.TestCase):
    def test_only_refused_logins_wait_longer(self):
        self.assertTrue(login_rejected(S30Exception("login failed response code [400] url", 2, 1)))
        self.assertFalse(login_rejected(S30Exception("login failed response code [502] url", 2, 1)))
        self.assertFalse(login_rejected(S30Exception("response code [401]", 401, 401)))

    def test_app_id_is_kept(self):
        with tempfile.TemporaryDirectory() as folder:
            self.assertEqual(load_app_id(folder), load_app_id(folder))


class PumpTest(unittest.TestCase):
    def test_keeps_going_until_the_login_expires(self):
        thermostat = make_thermostat(make_zone())
        thermostat.last_contact = None
        system = thermostat.api.system_list[0]
        system.update_system_online_cloud = AsyncMock()
        thermostat.api.messagePump = AsyncMock(side_effect=[True, False, S30Exception("bad gateway", 13, 502), False, S30Exception("expired", 401, 401)])
        with patch("main.asyncio.sleep", AsyncMock()), self.assertRaises(S30Exception) as caught:
            asyncio.run(thermostat.pump())
        self.assertEqual(caught.exception.error_code, 401)
        self.assertEqual(system.update_system_online_cloud.await_count, 1)
        self.assertTrue(thermostat.state()["online"])


if __name__ == "__main__":
    unittest.main()
