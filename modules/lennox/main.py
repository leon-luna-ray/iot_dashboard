"""Reads a Lennox thermostat through the Lennox cloud and sends its state to the
dashboard, in the format that /modules/README.md describes.

It only reads. Nothing here changes the thermostat. Temperatures are Celsius.
"""

import asyncio
import json
import logging
import os
import re
import signal
import time
from contextlib import suppress
from pathlib import Path
from urllib.parse import urlsplit

import aiomqtt
from lennoxs30api import EC_LOGIN, EC_UNAUTHORIZED, S30Exception, s30api_async
from lennoxs30api.s30api_async import LENNOX_BAD_STATUS

MODULE = "lennox"
# History is stored under this id, so it must never change
DEVICE = "lennox"
STATUS_TOPIC = f"home/modules/{MODULE}/status"
INFO_TOPIC = f"home/devices/{DEVICE}/info"
STATE_TOPIC = f"home/devices/{DEVICE}/state"
INFO = {
    "version": 1,
    "module": MODULE,
    "name": "Thermostat",
    "expireAfter": 300,
    "metrics": ["temperature", "humidity", "heat_to", "cool_to", "heating", "cooling"],
}

# The state goes out this often, and within a few seconds of a change
SEND_EVERY = 60
CHECK_EVERY = 5
BROKER_RETRY = 10

PUMP_EVERY = 15
PRESENCE_EVERY = 5 * 60
# No successful request to Lennox for this long means offline
STALE_AFTER = 2 * 60
# Lennox is silent when nothing changes, but this long may be a lost subscription
RECONNECT_AFTER = 60 * 60
RETRY = 60
# Repeated bad logins could lock the account
LOGIN_RETRY = 30 * 60

log = logging.getLogger("thermostat")


def celsius(fahrenheit):
    return None if fahrenheit is None else (fahrenheit - 32) * 5 / 9


def targets(zone, single):
    """Returns the temperatures the zone heats to and cools to, in Fahrenheit."""
    mode = zone.systemMode
    heats = mode in ("heat", "emergency heat", "heat and cool")
    cools = mode in ("cool", "heat and cool")
    return (
        (zone.sp if single else zone.hsp) if heats else None,
        (zone.sp if single else zone.csp) if cools else None,
    )


def describe(zone, single):
    heat_to, cool_to = targets(zone, single)
    values = {
        "temperature": None if zone.temperatureStatus in LENNOX_BAD_STATUS else celsius(zone.temperature),
        "humidity": None if zone.humidityStatus in LENNOX_BAD_STATUS else zone.humidity,
        "heat_to": celsius(heat_to),
        "cool_to": celsius(cool_to),
        "heating": int(zone.tempOperation == "heating"),
        "cooling": int(zone.tempOperation == "cooling"),
    }
    return {
        "online": True,
        "values": {key: value for key, value in values.items() if value is not None},
        "text": {"mode": zone.systemMode} if zone.systemMode else {},
    }


def login_rejected(error):
    """Tells a refused login from a Lennox server problem, which is worth retrying sooner."""
    return error.error_code == EC_LOGIN and re.search(r"response code \[4\d\d\]", error.message) is not None


def load_app_id(folder):
    """Returns this client's own id. Lennox needs it to stay the same between runs."""
    path = Path(folder) / "app_id"
    if path.exists() and (saved := path.read_text().strip()):
        return saved
    app_id = s30api_async.generate_v2_app_id()
    path.write_text(app_id)
    return app_id


class Thermostat:
    def __init__(self, api):
        self.api = api
        self.last_contact = None

    def state(self):
        offline = {"online": False}
        if self.last_contact is None or time.monotonic() - self.last_contact > STALE_AFTER:
            return offline
        for system in self.api.system_list:
            if system.cloud_status != "online" or not system.config_complete():
                continue
            for zone in system.zone_list:
                if zone.is_zone_active() and not zone.is_zone_disabled:
                    return describe(zone, system.single_setpoint_mode)
        return offline

    async def run(self):
        while True:
            wait = RETRY
            try:
                await self.api.serverConnect()
                log.info("Connected to Lennox")
                for system in self.api.system_list:
                    await self.api.subscribe(system)
                await self.pump()
            except S30Exception as error:
                # The message can hold account details, so only the codes are logged
                log.warning("Lennox error %s, reference %s", error.error_code, error.reference)
                if login_rejected(error):
                    wait = LOGIN_RETRY
                    log.error("Lennox refused the login. Check LENNOX_EMAIL and LENNOX_PASSWORD, then restart.")
            except Exception as error:
                log.error("Unexpected %s", type(error).__name__)
            await asyncio.sleep(wait)

    async def pump(self):
        """Applies messages from Lennox until the connection has to be made again."""
        last_message = last_success = time.monotonic()
        last_presence = 0
        while True:
            try:
                received = await self.api.messagePump()
                now = self.last_contact = last_success = time.monotonic()
                if received:
                    last_message = now
                elif now - last_message > RECONNECT_AFTER:
                    log.info("No messages for an hour, reconnecting")
                    return
                if not last_presence or now - last_presence > PRESENCE_EVERY:
                    last_presence = now
                    for system in self.api.system_list:
                        await system.update_system_online_cloud()
                if received:
                    continue
            except S30Exception as error:
                if error.error_code == EC_UNAUTHORIZED or time.monotonic() - last_success > PRESENCE_EVERY:
                    raise
                log.info("Lennox error %s, reference %s", error.error_code, error.reference)
            await asyncio.sleep(PUMP_EVERY)


async def send(thermostat, client):
    """Sends the state to the broker until the connection breaks."""
    await client.publish(STATUS_TOPIC, "online", qos=1, retain=True)
    await client.publish(INFO_TOPIC, json.dumps(INFO), qos=1, retain=True)
    sent, sent_at = None, 0
    while True:
        state = thermostat.state()
        if state != sent or time.monotonic() - sent_at >= SEND_EVERY:
            await client.publish(STATE_TOPIC, json.dumps({"time": int(time.time()), **state}), qos=1, retain=True)
            sent, sent_at = state, time.monotonic()
        # No messages come in, but waiting for one notices a lost connection at once
        with suppress(TimeoutError):
            await asyncio.wait_for(anext(client.messages), CHECK_EVERY)


async def keep_sending(thermostat, url):
    broker = urlsplit(url)
    while True:
        try:
            # The broker sends the will by itself if this module dies
            will = aiomqtt.Will(STATUS_TOPIC, "offline", qos=1, retain=True)
            async with aiomqtt.Client(broker.hostname, broker.port or 1883, identifier=MODULE, will=will) as client:
                log.info("Connected to the MQTT broker")
                try:
                    await send(thermostat, client)
                except asyncio.CancelledError:
                    await client.publish(STATUS_TOPIC, "offline", qos=1, retain=True)
                    raise
        except aiomqtt.MqttError as error:
            log.warning("MQTT broker: %s", error)
        await asyncio.sleep(BROKER_RETRY)


async def run(email, password):
    api = s30api_async.cloud(
        email,
        password,
        cloud_api_version="v2",
        app_id=load_app_id(os.getenv("DATA_DIR", ".")),
        message_debug_logging=False,
    )
    thermostat = Thermostat(api)
    try:
        await asyncio.gather(thermostat.run(), keep_sending(thermostat, os.getenv("MQTT_URL", "tcp://localhost:1883")))
    finally:
        with suppress(Exception):
            await asyncio.wait_for(api.shutdown(), 5)


async def main():
    logging.basicConfig(level=logging.INFO, format="%(message)s")
    # The library logs server answers, which can hold account details
    logging.getLogger("lennoxs30api").setLevel(logging.CRITICAL + 1)

    email, password = os.getenv("LENNOX_EMAIL"), os.getenv("LENNOX_PASSWORD")
    if email and password:
        task = asyncio.create_task(run(email, password))
    else:
        log.info("Set LENNOX_EMAIL and LENNOX_PASSWORD, then start again")
        task = asyncio.create_task(asyncio.Event().wait())
    for name in (signal.SIGINT, signal.SIGTERM):
        asyncio.get_running_loop().add_signal_handler(name, task.cancel)
    with suppress(asyncio.CancelledError):
        await task


if __name__ == "__main__":
    asyncio.run(main())
