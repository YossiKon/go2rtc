# go2rtc with the Roborock fresh-tokens fix (Home Assistant app repository)

Temporary Home Assistant app that builds go2rtc from the
[roborock-fresh-tokens](https://github.com/YossiKon/go2rtc/tree/roborock-fresh-tokens) branch
(upstream 1.11.0 + two commits):

- the `roborock://` source takes the current account tokens from the Home Assistant config on
  each connect, so a link saved in `go2rtc.yaml` keeps working after the Roborock integration
  is re-authenticated (before: `streams: wrong login`)
- the MQTT login error reports the real CONNACK return code

Remove it and go back to the official app once the fix is merged upstream.

Add this repository to Home Assistant as:

    https://github.com/YossiKon/go2rtc#hassio-addon

It uses the same ports and the same `/config/go2rtc.yaml` as the official go2rtc app,
so stop the official one before starting this one.
