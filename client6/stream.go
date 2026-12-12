package client6

import (
	"encoding/gob"
	//"errors"
	//"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"

	//conf "github.com/western/sockets/conf6"
	share "github.com/western/fiberinterstate/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------------

func (clt *TClient) StartUnixTcp() error {

	// net.Dial
	// Known networks are "tcp", "tcp4" (IPv4-only), "tcp6" (IPv6-only),
	// "udp", "udp4" (IPv4-only), "udp6" (IPv6-only), "ip", "ip4" (IPv4-only), "ip6" (IPv6-only), "unix", "unixgram" and "unixpacket".

	conn, err := net.Dial(clt.NetwStr, clt.AddrStr)
	if err != nil {
		return err
	}
	clt.Conn = conn

	//share.EventLogAdd("StartUnixTcp", "client started", clt.NetwStr, clt.AddrStr, "Version 0.6")

	// ------------------------------------------------------------------------------------------------------------

	// graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown

		share.EventLogAdd("StartUnixTcp", "client got interrupt signal. shutdown")
		clt.Stop()
		os.Exit(1)
	}()

	// ------------------------------------------------------------------------------------------------------------

	// ---------------------------------------------------------------------------------------------------

	// Init Encoder and Decoder ONE TIME per connection
	clt.Encoder = gob.NewEncoder(conn)
	clt.Decoder = gob.NewDecoder(conn)

	// ---------------------------------------------------------------------------------------------------
	// MIDDLEWARE

	clt.MiddlewareProcessing()

	// ---------------------------------------------------------------------------------------------------
	// ONSERVERCONNECT
	// OnServerConnect []func(*TClient)

	for _, fn := range clt.OnServerConnect {
		fn(clt)
	}

	// ---------------------------------------------------------------------------------------------------

	go clt.HandleRead()

	return nil
}

func (clt *TClient) Stop() {

	share.EventLogAdd("Stop", "call client stop")
	close(clt.wait_ch)
	clt.Conn.Close()
}

func (clt *TClient) Wait() {

	select {
	case <-clt.wait_ch:

		return
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------------

func (clt *TClient) HandleRead() {

	for {

		var envl transport.Envelope

		err := clt.Decoder.Decode(&envl)
		if err != nil {
			if err == io.EOF {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERDISCONNECT
				// OnServerDisconnect []func(*TClient)

				for _, fn := range clt.OnServerDisconnect {
					fn(clt)
				}

				// ---------------------------------------------------------------------------------------------------

				//share.EventLogAdd("HandleRead", "client disconnected. yyy")
				//srv.removeClient(client)

				clt.Stop()

			} else {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERERROR
				// OnServerError []func(*TClient, error)

				for _, fn := range clt.OnServerError {
					fn(clt, err)
				}

				//share.EventLogAdd("HandleRead", "decode error", err.Error())
			}
			return
		}

		// ---------------------------------------------------------------------------------------------------
		// ONENVELOPEREAD
		// OnEnvelopeRead func(*TClient, *Envelope)
		/*
			for _, fn := range clt.OnEnvelopeRead {
				fn(clt, &envl)
			}
		*/
		for i := len(clt.OnEnvelopeRead) - 1; i >= 0; i-- {
			fn := clt.OnEnvelopeRead[i]
			fn(clt, &envl)
		}

		// ---------------------------------------------------------------------------------------------------

		//share.EventLogAdd("HandleRead", "got envl.Type=", envl.Type)

		// ---------------------------------------------------------------------------------------------------
		// ONSERVERREAD
		// OnServerRead []func(*TClient, transport.Envelope)

		for _, fn := range clt.OnServerRead {
			fn(clt, envl)
		}

		// ---------------------------------------------------------------------------------------------------

	}

}

// ------------------------------------------------------------------------------------------------------------------------------------------
