package roborock

import (
	"time"

	"github.com/AlexxIT/go2rtc/pkg/core"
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
		done <- c.StopCameraPreview(previewClientID)
	}()

	select {
	case err := <-done:
		Logf("[roborock] stop preview: %v", err)
	case <-time.After(3 * time.Second):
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
