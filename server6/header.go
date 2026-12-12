package server6

import (
	"net"
	"sync"

	//share "github.com/western/sockets/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------------

type TServer struct {
	NetwStr string // "tcp" "unix" "udp"
	AddrStr string // "/tmp/server.sock" ":7575" "127.0.0.1:7575"

	Listener net.Listener // tcp and unix

	PacketConn net.PacketConn // udp
	SendChan   chan UDPpacket // udp
	RecvChan   chan UDPpacket // udp

	wait_ch chan struct{}

	NextMU sync.RWMutex
	NextID int

	MessageMU sync.RWMutex
	MessageID int

	Clients map[int]*BClient

	//PreConnect []PreConnectStruct
	PreClientConnect []func(*BClient)
	PreClientRead    []func(*BClient, transport.Envelope, chan struct{})

	OnClientConnect    []func(*BClient)
	OnClientRead       []func(*BClient, transport.Envelope)
	OnClientDisconnect []func(*BClient)
	OnClientError      []func(*BClient, error)

	OnEnvelopeRead  []func(*BClient, *transport.Envelope)
	OnEnvelopeWrite []func(*BClient, *transport.Envelope)

	//TLSSecure bool,
	//TLSSecureEnforce bool,
	//PrivateKey     []byte,
	//PublicKey      []byte,
	//PrivateKey   *rsa.PrivateKey,
	//PublicKey    *rsa.PublicKey,

}

/*
type PreConnectStruct struct {
	OnClientConnect []func(*BClient)
	OnClientRead    []func(*BClient, transport.Envelope)
}
*/

const (
	ClientConnect    int = iota + 1 // 1
	ClientRead                      // 2
	ClientDisconnect                // 3
	ClientError                     // 4

	PreClientConnect
	PreClientRead

	EnvelopeRead
	EnvelopeWrite
)

// ------------------------------------------------------------------------------------------------------------------------------------------
