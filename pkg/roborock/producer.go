package roborock

import (
	"time"

	"github.com/AlexxIT/go2rtc/pkg/core"
	"github.com/AlexxIT/go2rtc/pkg/roborock/iot"
)

func (c *Client) GetMedias() []*core.Media {
	return c.conn.GetMedias()
}

func (c *Client) GetTrack(media *core.Media, codec *core.Codec) (*core.Receiver, error) {
	if media.Kind == core.KindAudio {
		c.audio = true
	}

	return c.conn.GetTrack(media, codec)
}

func (c *Client) AddTrack(media *core.Media, codec *core.Codec, track *core.Receiver) error {
	c.backchannel = true
	return c.conn.AddTrack(media, codec, track)
}

func (c *Client) Start() error {
	if c.audio || c.backchannel {
		if err := c.StartVoiceChat(); err != nil {
			return err
		}

		if c.backchannel {
			if err := c.SetVoiceChatVolume(80); err != nil {
				return err
			}
		}
	}
	return c.conn.Start()
}

func (c *Client) Stop() error {
	// Release the camera on the robot. Without this the robot keeps the
	// session for a while and the next connect in this time fails.
	done := make(chan error, 1)
	go func() {
		err := c.StopCameraPreview(previewClientID)
		if err != nil {
			// MQTT connection can be closed after a long silence while the
			// video goes over WebRTC, so open a new one only for the stop
			if conn, err2 := iot.Dial(c.url); err2 == nil {
				old := c.iot
				c.iot = conn
				_ = old.Close()
				err = c.StopCameraPreview(previewClientID)
			}
		}
		done <- err
	}()

	select {
	case err := <-done:
		Logf("[roborock] stop preview: %v", err)
	case <-time.After(8 * time.Second):
		Logf("[roborock] stop preview: no answer")
	}

	_ = c.iot.Close()

	if c.conn == nil {
		return nil
	}
	return c.conn.Stop()
}

func (c *Client) MarshalJSON() ([]byte, error) {
	return c.conn.MarshalJSON()
}
