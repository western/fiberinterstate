package client6

import (
	"encoding/gob"
	//"errors"
	//"fmt"
	"net"
	"sync"

	transport "github.com/western/fiberinterstate/transport6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------------

type TClient struct {
	NetwStr string // "tcp" "unix" "udp"
	AddrStr string // "/tmp/server.sock" ":7575" "127.0.0.1:7575"
	Conn    net.Conn

	//socketPath string
	//conn       *net.UnixConn
	//Codec      Codec
	//UDPConn *net.UDPConn
	//NetAddr net.Addr // for UDP

	Decoder *gob.Decoder
	Encoder *gob.Encoder

	//RecvChan chan transport.Envelope
	SendChan chan transport.Envelope

	wait_ch chan struct{}

	MessageMU sync.RWMutex
	MessageID int

	PreServerConnect []func(*TClient)
	PreServerRead    []func(*TClient, transport.Envelope, chan struct{})

	OnServerConnect    []func(*TClient)
	OnServerRead       []func(*TClient, transport.Envelope)
	OnServerDisconnect []func(*TClient)
	OnServerError      []func(*TClient, error)

	OnEnvelopeRead  []func(*TClient, *transport.Envelope)
	OnEnvelopeWrite []func(*TClient, *transport.Envelope)

	//PrivateKey     []byte
	//PublicKey      []byte
}

const (
	ServerConnect    int = iota + 1 // 1
	ServerRead                      // 2
	ServerDisconnect                // 3
	ServerError                     // 4

	PreServerConnect
	PreServerRead

	EnvelopeRead
	EnvelopeWrite
)

// ------------------------------------------------------------------------------------------------------------------------------------------
