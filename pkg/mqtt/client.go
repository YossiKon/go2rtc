package mqtt

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

const Timeout = time.Second * 5

type Client struct {
	conn net.Conn
	mid  uint16
	v5   bool // MQTT 5.0 instead of MQTT 3.1.1
}

func NewClient(conn net.Conn) *Client {
	return &Client{conn: conn, mid: 2}
}

func (c *Client) Connect(clientID, username, password string) (err error) {
	return c.connect(clientID, username, password, false)
}

// ConnectV5 - same as Connect, but with MQTT 5.0 protocol
func (c *Client) ConnectV5(clientID, username, password string) (err error) {
	return c.connect(clientID, username, password, true)
}

func (c *Client) connect(clientID, username, password string, v5 bool) (err error) {
	if err = c.conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return
	}

	c.v5 = v5

	msg := NewConnect(clientID, username, password, v5)
	if _, err = c.conn.Write(msg.b); err != nil {
		return
	}

	b := make([]byte, 1)
	if _, err = io.ReadFull(c.conn, b); err != nil {
		return
	}
	if b[0] != CONNACK {
		return fmt.Errorf("mqtt: wrong connack type 0x%02x", b[0])
	}

	size, err := ReadLen(c.conn)
	if err != nil {
		return
	}
	if size < 2 || size > 1024 {
		return errors.New("mqtt: wrong connack size")
	}

	b = make([]byte, size)
	if _, err = io.ReadFull(c.conn, b); err != nil {
		return
	}

	// b[0] - flags (session present), b[1] - return code (3.1.1) or reason code (5.0)
	if b[1] != 0 {
		return fmt.Errorf("wrong login (mqtt connack code %d)", b[1])
	}

	return
}

func (c *Client) Subscribe(topic string) (err error) {
	if err = c.conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return
	}

	c.mid++
	msg := NewSubscribe(c.mid, topic, 1, c.v5)
	_, err = c.conn.Write(msg.b)
	return
}

func (c *Client) Publish(topic string, payload []byte) (err error) {
	if err = c.conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return
	}

	c.mid++
	msg := NewPublishQOS1(c.mid, topic, payload, c.v5)
	_, err = c.conn.Write(msg.b)
	return
}

func (c *Client) Read() (string, []byte, error) {
	if err := c.conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return "", nil, err
	}

	b := make([]byte, 1)
	if _, err := io.ReadFull(c.conn, b); err != nil {
		return "", nil, err
	}

	size, err := ReadLen(c.conn)
	if err != nil {
		return "", nil, err
	}

	b0 := b[0]
	b = make([]byte, size)
	if _, err = io.ReadFull(c.conn, b); err != nil {
		return "", nil, err
	}

	if b0&0xF0 != PUBLISH {
		return "", nil, nil
	}

	if len(b) < 2 {
		return "", nil, errors.New("wrong topic size")
	}

	i := int(binary.BigEndian.Uint16(b))
	b = b[2:]
	if i > len(b) {
		return "", nil, errors.New("wrong topic size")
	}

	topic := string(b[:i])
	b = b[i:]

	if qos := (b0 >> 1) & 0b11; qos != 0 {
		if len(b) < 2 {
			return "", nil, errors.New("wrong packet id size")
		}
		// response with packet ID
		_, _ = c.conn.Write([]byte{PUBACK, 2, b[0], b[1]})
		b = b[2:]
	}

	if c.v5 {
		// skip MQTT 5.0 properties
		var n, shift, k int
		for {
			if k >= len(b) || k > 3 {
				return "", nil, errors.New("wrong properties size")
			}
			n += int(b[k]&0x7F) << shift
			shift += 7
			k++
			if b[k-1]&0x80 == 0 {
				break
			}
		}
		if k+n > len(b) {
			return "", nil, errors.New("wrong properties size")
		}
		b = b[k+n:]
	}

	return topic, b, nil
}

func (c *Client) Close() error {
	// TODO: Teardown
	return c.conn.Close()
}
