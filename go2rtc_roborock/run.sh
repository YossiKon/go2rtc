#!/bin/sh
# go2rtc + a small control channel over the app stdin (Home Assistant action
# hassio.app_stdin), used to keep a stream open for a limited time:
#   warm <stream> <seconds>   keep the stream open (data goes to /dev/null)
#   snap <stream>             fetch one frame into the frame cache
#   stop                      close it now
# Nothing is written to disk.

go2rtc -config /config/go2rtc.yaml &
MAIN=$!

# keep <stream> <seconds>: hold the stream open, reconnect if it drops
keep() {
  end=$(( $(date +%s) + $2 ))
  C=""
  trap '[ -n "$C" ] && kill "$C" 2>/dev/null; exit 0' TERM INT
  while [ "$(date +%s)" -lt "$end" ]; do
    left=$(( end - $(date +%s) ))
    timeout "$left" wget -q -O /dev/null "http://127.0.0.1:1984/api/stream.mp4?src=$1" &
    C=$!
    wait "$C"
    sleep 3
  done
}

control() {
  W=""
  while IFS= read -r line; do
    cmd=$(printf '%s' "$line" | tr -d '"\r')
    case "$cmd" in
      "warm "*)
        name=$(printf '%s' "$cmd" | cut -d' ' -f2 | tr -cd 'A-Za-z0-9._-')
        secs=$(printf '%s' "$cmd" | cut -d' ' -f3 | tr -cd '0-9')
        [ -z "$name" ] && continue
        [ -z "$secs" ] && secs=60
        [ "$secs" -gt 3600 ] && secs=3600
        # start the new reader before closing the old one, so the stream
        # never stays without a consumer and is not closed in between
        OLD=$W
        keep "$name" "$secs" &
        W=$!
        if [ -n "$OLD" ]; then
          sleep 2
          kill "$OLD" 2>/dev/null
        fi
        echo "[control] warm $name ${secs}s"
        ;;
      "snap "*)
        # fetch one frame into the go2rtc frame cache without giving up early;
        # a client with a short timeout (Home Assistant: 10 s) then gets it at once
        name=$(printf '%s' "$cmd" | cut -d' ' -f2 | tr -cd 'A-Za-z0-9._-')
        [ -z "$name" ] && continue
        timeout 30 wget -q -O /dev/null "http://127.0.0.1:1984/api/frame.jpeg?src=$name&cache=8s" &
        ;;
      "stop")
        [ -n "$W" ] && kill "$W" 2>/dev/null
        W=""
        echo "[control] stop"
        ;;
    esac
  done
}

# a background job gets /dev/null as stdin, so keep the real one on fd 3
exec 3<&0
control <&3 &
CTL=$!

trap 'kill "$MAIN" "$CTL" 2>/dev/null' TERM INT
wait "$MAIN"
