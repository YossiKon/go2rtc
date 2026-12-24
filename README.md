# go2rtc with the Roborock MQTT login fix (Home Assistant app repository)

Temporary Home Assistant app that builds go2rtc from the
[roborock-hass-auth](https://github.com/YossiKon/go2rtc/tree/roborock-hass-auth) branch
(upstream 1.11.0 + two commits). It fixes `streams: wrong login` for the Roborock source
(AlexxIT/go2rtc#2799). Remove it and go back to the official app once the fix is merged upstream.

Add this repository to Home Assistant as:

    https://github.com/YossiKon/go2rtc#hassio-addon

It uses the same ports and the same `/config/go2rtc.yaml` as the official go2rtc app,
so stop the official one before starting this one.
