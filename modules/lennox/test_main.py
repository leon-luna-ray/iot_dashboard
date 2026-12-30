import asyncio
import json
import tempfile
import time
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import AsyncMock, patch

from lennoxs30api import S30Exception

from main import INFO, INFO_TOPIC, STALE_AFTER, STATE_TOPIC, STATUS_TOPIC, Thermostat, describe, load_app_id, login_rejected, send

EXAMPLES = Path(__file__).parent.parent / "examples"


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
        got = describe(make_zone(systemMode=mode), single)["values"]
        for key, want in (("heat_to", heat), ("cool_to", cool)):
            if want is None:
                self.assertNotIn(key, got, mode)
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
        got = describe(make_zone(humidityStatus="error"), False)["values"]
        self.assertNotIn("humidity", got)
        self.assertAlmostEqual(got["temperature"], 21.11, places=2)


class StateTest(unittest.TestCase):
    def test_online(self):
        got = make_thermostat(make_zone()).state()
        self.assertTrue(got["online"])
        self.assertEqual((got["values"]["heating"], got["values"]["cooling"]), (1, 0))

    def test_offline_hides_old_values(self):
        offline = {"online": False}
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


class SendTest(unittest.TestCase):
    def test_messages_match_the_examples(self):
        thermostat = make_thermostat(make_zone(temperature=68, humidity=40, hsp=77))
        messages = AsyncMock()
        messages.__anext__.side_effect = [TimeoutError, TimeoutError, asyncio.CancelledError]
        client = SimpleNamespace(publish=AsyncMock(), messages=messages)
        # Three rounds without a change send the state once
        with patch("main.time.time", lambda: 1798604074.9):
            with self.assertRaises(asyncio.CancelledError):
                asyncio.run(send(thermostat, client))
        sent = [call.args for call in client.publish.await_args_list]
        self.assertEqual([topic for topic, _ in sent], [STATUS_TOPIC, INFO_TOPIC, STATE_TOPIC])
        self.assertTrue(all(call.kwargs == {"qos": 1, "retain": True} for call in client.publish.await_args_list))
        self.assertEqual(INFO, json.loads((EXAMPLES / "lennox-info.json").read_text()))
        self.assertEqual(json.loads(sent[2][1]), json.loads((EXAMPLES / "lennox-state.json").read_text()))


if __name__ == "__main__":
    unittest.main()
