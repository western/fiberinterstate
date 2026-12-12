package server6

import (
	"encoding/gob"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
	//"time"

	//conf "github.com/western/sockets/conf6"
	share "github.com/western/fiberinterstate/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) StartUnixTcp() error {

	srv.removeSocket()

	// The network must be "tcp", "tcp4", "tcp6", "unix" or "unixpacket".

	listener, err := net.Listen(srv.NetwStr, srv.AddrStr)
	if err != nil {
		//share.EventLogAdd("StartUnixTcp", "net.Listen err", err.Error())
		return err
	}
	srv.Listener = listener

	//share.EventLogAdd("StartUnixTcp", "server started", srv.NetwStr, srv.AddrStr, "Version 0.6")

	// ------------------------------------------------------------------------------------------------------------

	// graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown

		//share.EventLogAdd("StartUnixTcp", "got interrupt signal. shutdown")
		listener.Close()
		os.Exit(1)
	}()

	// ------------------------------------------------------------------------------------------------------------

	for {
		conn, err := listener.Accept()
		if err != nil {

			//share.EventLogAdd("StartUnixTcp", "accept err", err.Error())
			continue
		}

		go srv.HandleConnection(conn)

		select {
		//case <-time.After(100 * time.Millisecond):
		//share.EventLogAdd("StartUnixTcp", "time.After")
		//continue
		case <-srv.wait_ch:
			//share.EventLogAdd("StartUnixTcp", "listener accept mainloop break")
			return nil
		default:

		}
	}
}

func (srv *TServer) Stop() {

	share.EventLogAdd("Stop", "call server stop")
	close(srv.wait_ch)
	srv.Listener.Close()

	// --------------------------------------------------------------------------------------------------------

	share.EventLogAdd("Stop", "close all connections")

	// close all clients
	srv.NextMU.RLock()
	for _, c := range srv.Clients {
		c.ClientClose()
	}
	srv.NextMU.RUnlock()

	// --------------------------------------------------------------------------------------------------------

	srv.removeSocket()

	share.EventLogAdd("Stop", "server stop with Exit(0)")
	os.Exit(0)
}

func (srv *TServer) Wait() {

	select {
	case <-srv.wait_ch:

		return
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) HandleConnection(conn net.Conn) {

	client := &BClient{
		Conn: conn,

		Outbox: make(chan transport.Envelope, 10),
		done:   make(chan struct{}),

		Decoder: gob.NewDecoder(conn),
		Encoder: gob.NewEncoder(conn),

		Server: srv,
	}

	srv.addClient(client)

	// ------------------------------------------------------------------------------------------------------------
	// MIDDLEWARE

	srv.MiddlewareProcessing(client)

	// ---------------------------------------------------------------------------------------------------
	// ONCLIENTCONNECT
	// OnClientConnect func(*BClient)

	for _, fn := range srv.OnClientConnect {
		fn(client)
	}

	// ---------------------------------------------------------------------------------------------------

	go srv.HandleRead(client)
	go srv.HandleWrite(client)

	select {
	case <-srv.wait_ch:
		//share.EventLogAdd("HandleConnection", "listener mainloop break")
		return
	}

}

// ------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) HandleRead(client *BClient) {

	for {

		var envl transport.Envelope

		err := client.Decoder.Decode(&envl)
		if err != nil {
			if err == io.EOF {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTDISCONNECT
				// OnClientDisconnect func(*BClient)

				for _, fn := range srv.OnClientDisconnect {
					fn(client)
				}

				// ---------------------------------------------------------------------------------------------------

				//share.EventLogAdd("HandleRead", "client disconnected. yyy")
				srv.removeClient(client)

			} else {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTERROR
				// OnClientError func(*BClient, error)

				for _, fn := range srv.OnClientError {
					fn(client, err)
				}

				//share.EventLogAdd("HandleRead", "decode error", err.Error())
			}
			return
		}

		// ---------------------------------------------------------------------------------------------------
		// ONENVELOPEREAD
		// OnEnvelopeRead func(*BClient, *Envelope)

		for i := len(srv.OnEnvelopeRead) - 1; i >= 0; i-- {
			fn := srv.OnEnvelopeRead[i]
			fn(client, &envl)
		}

		// ---------------------------------------------------------------------------------------------------

		// ---------------------------------------------------------------------------------------------------
		// ONCLIENTREAD
		// OnClientRead func(*BClient, Envelope)

		for _, fn := range srv.OnClientRead {
			fn(client, envl)
		}

		// ---------------------------------------------------------------------------------------------------

	}
}

func (srv *TServer) HandleWrite(client *BClient) {

	for {

		select {
		case resp := <-client.Outbox:

			if err := client.Encoder.Encode(resp); err != nil {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTERROR
				// OnClientError func(*BClient, error)

				for _, fn := range srv.OnClientError {
					fn(client, err)
				}

				//share.EventLogAdd("HandleWrite", "encode error", err.Error())
				return
			}

		//case <-time.After(100 * time.Millisecond):
		//share.EventLogAdd("HandleWrite", "time.After")
		//continue
		case <-srv.wait_ch:
			//share.EventLogAdd("HandleWrite", "listener mainloop break")
			return
		default:

		}
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------------
