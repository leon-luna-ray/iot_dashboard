"""Reads a Lennox thermostat through the Lennox cloud and serves its state as JSON.

It only reads. Nothing here changes the thermostat. Temperatures are Celsius.
"""

import asyncio
import logging
import os
import re
import time
from contextlib import suppress
from pathlib import Path

from aiohttp import web
from lennoxs30api import EC_LOGIN, EC_UNAUTHORIZED, S30Exception, s30api_async
from lennoxs30api.s30api_async import LENNOX_BAD_STATUS

PORT = 8000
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
    return {
        "temperature": None if zone.temperatureStatus in LENNOX_BAD_STATUS else celsius(zone.temperature),
        "humidity": None if zone.humidityStatus in LENNOX_BAD_STATUS else zone.humidity,
        "heatTo": celsius(heat_to),
        "coolTo": celsius(cool_to),
        "mode": zone.systemMode,
        "running": zone.tempOperation,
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
        if self.api is None:
            return {"configured": False, "online": False}
        offline = {"configured": True, "online": False}
        if self.last_contact is None or time.monotonic() - self.last_contact > STALE_AFTER:
            return offline
        for system in self.api.system_list:
            if system.cloud_status != "online" or not system.config_complete():
                continue
            for zone in system.zone_list:
                if zone.is_zone_active() and not zone.is_zone_disabled:
                    return {"configured": True, "online": True, **describe(zone, system.single_setpoint_mode)}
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


def connect():
    email, password = os.getenv("LENNOX_EMAIL"), os.getenv("LENNOX_PASSWORD")
    if not email or not password:
        log.info("No Lennox login set, staying idle")
        return None
    return s30api_async.cloud(
        email,
        password,
        cloud_api_version="v2",
        app_id=load_app_id(os.getenv("DATA_DIR", ".")),
        message_debug_logging=False,
    )


async def lifespan(app):
    thermostat = app[THERMOSTAT]
    if thermostat.api is None:
        yield
        return
    task = asyncio.create_task(thermostat.run())
    yield
    task.cancel()
    with suppress(asyncio.CancelledError):
        await task
    with suppress(Exception):
        await asyncio.wait_for(thermostat.api.shutdown(), 5)


THERMOSTAT = web.AppKey("thermostat", Thermostat)


async def get_state(request):
    return web.json_response(request.app[THERMOSTAT].state())


def main():
    logging.basicConfig(level=logging.INFO, format="%(message)s")
    # The library logs server answers, which can hold account details
    logging.getLogger("lennoxs30api").setLevel(logging.CRITICAL + 1)
    app = web.Application()
    app[THERMOSTAT] = Thermostat(connect())
    app.router.add_get("/state", get_state)
    app.cleanup_ctx.append(lifespan)
    web.run_app(app, port=PORT, access_log=None, print=None)


if __name__ == "__main__":
    main()
