package server6

import (
	"encoding/gob"
	"net"
	"sync"

	transport "github.com/western/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------------
// BClient

type BClient struct {
	ID int

	Conn       net.Conn
	PacketConn net.PacketConn // for udp
	NetAddr    net.Addr       // for udp

	Outbox chan transport.Envelope

	done chan struct{}
	once sync.Once

	Decoder *gob.Decoder
	Encoder *gob.Encoder

	Server *TServer

	//TLSSecure bool,
	//PrivateKey     []byte,
	//PublicKey      []byte,

	//PrivateKey *rsa.PrivateKey
	//PublicKey *rsa.PublicKey
	//Password []byte

}

func (c *BClient) ClientClose() {
	c.once.Do(func() {
		close(c.done)
		c.Conn.Close()
	})
}

func (c *BClient) PutToOutbox(envl transport.Envelope) {

	// ---------------------------------------------------------------------------------------------------
	// ONENVELOPEWRITE
	// OnEnvelopeWrite func(*BClient, *Envelope)

	for _, fn := range c.Server.OnEnvelopeWrite {
		fn(c, &envl)
	}

	// ---------------------------------------------------------------------------------------------------

	if c.Server.NetwStr == "udp" {

		c.Server.SendUDP(c, envl)

	} else {

		c.Outbox <- envl
	}
}
