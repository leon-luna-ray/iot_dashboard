# Sensor modules

A module reads one brand of sensor and sends the readings to the dashboard over MQTT, in the format below. The dashboard knows nothing about brands, so a module can be written in any language.

| Module | Reads | Written in |
| --- | --- | --- |
| [qingping](qingping) | Qingping air sensors | Go |
| [lennox](lennox) | Lennox iComfort thermostats | Python |

## Topics

| Topic | Retained | Content |
| --- | --- | --- |
| `home/modules/<module>/status` | yes | `online` or `offline`, as plain text |
| `home/devices/<device>/info` | yes | What the device is and what it measures |
| `home/devices/<device>/state` | yes | The newest values |
| `home/devices/<device>/history` | no | Past values, if the module can get them |
| `home/dashboard/ready` | yes | Sent by the dashboard. See [Past readings](#past-readings). |

Send everything with QoS 1. Ids are lowercase letters, digits and `-`, up to 40 characters. History is stored under the device id, so never change it.

There are complete messages in [examples/](examples), and the tests of the dashboard and of both modules check against them.

## Info

Send it when the module connects, and again when it changes.

```json
{
  "version": 1,
  "module": "radon-reader",
  "name": "Basement",
  "expireAfter": 7200,
  "metrics": ["temperature", {"key": "radon", "label": "Radon", "unit": "Bq/m³"}]
}
```

- `version` is the version of this format, always `1` for now.
- `expireAfter` is after how many seconds without a new state the device counts as offline. The default is 300.
- `metrics` lists what the device really measures.

These metrics have a fixed name and unit, so the key is enough:

| Key | Unit | On the page |
| --- | --- | --- |
| `temperature` | °C | Air tiles |
| `humidity` | % | Air tiles |
| `co2` | ppm | Air tiles |
| `pm25`, `pm10` | µg/m³ | Air tiles |
| `battery` | % | Below the chart |
| `heat_to`, `cool_to` | °C | Thermostat block |
| `heating`, `cooling` | `1` or `0` | Thermostat block |

Anything else needs a `key`, a `label` and a `unit`, and gets a plain tile. Keys are lowercase letters, digits and `_`, start with a letter, and have up to 32 characters. `time` is reserved.

## State

```json
{
  "time": 1798604074,
  "online": true,
  "values": {"temperature": 20, "heat_to": 25, "heating": 1, "cooling": 0},
  "text": {"mode": "heat"}
}
```

- `time` is when the device measured, in Unix seconds.
- `values` are numbers and are saved. Leave out a missing value, and never send `0` for it.
- `text` is optional. It is shown live and not saved. The page uses `mode` of a thermostat: `heat`, `cool`, `heat and cool`, `emergency heat` or `off`.
- When the device can't be reached, send `{"time": ..., "online": false}`.
- Send `heating` and `cooling` at least once a minute. The run time doesn't count silences longer than two minutes.

A device shows as online when its module is `online`, its state says `online`, and that state isn't older than `expireAfter`.

## Past readings

A `history` message is a list of up to 200 readings:

```json
[{"time": 1798603954, "values": {"temperature": 21}}, {"time": 1798604014, "values": {"temperature": 21.1}}]
```

Readings that are already saved are skipped, so sending one twice does no harm.

Wait for a message on `home/dashboard/ready` before sending history. From then on, the broker keeps messages for the dashboard while it is away.

## Write a module

1. Make a folder here with a `Dockerfile`.
2. Connect to the broker at `MQTT_URL`, with the module id as the client id and a last will of `offline` on `home/modules/<module>/status`. The broker sends it if the module dies.
3. After every connect, send `online` to that topic, then the info. Send `offline` before a normal stop.
4. Send the state when it changes, and at least every few minutes.
5. Add the module to `compose.yaml` with its own profile, like the others, and turn it on in `.env`.

To try the format without writing a module, send a message by hand:

```sh
docker compose exec mosquitto mosquitto_pub -q 1 -r -t home/modules/test/status -m online
docker compose exec mosquitto mosquitto_pub -q 1 -r -t home/devices/test/info -m '{"version":1,"module":"test","name":"Test","metrics":["co2"]}'
docker compose exec mosquitto mosquitto_pub -q 1 -r -t home/devices/test/state -m "{\"time\":$(date +%s),\"online\":true,\"values\":{\"co2\":650}}"
```

To remove a device from the page, send an empty info message. Its history stays in the database.

```sh
docker compose exec mosquitto mosquitto_pub -q 1 -r -n -t home/devices/test/info
```
