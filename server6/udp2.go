package server6

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	//conf "github.com/western/sockets/conf6"
	share "github.com/western/fiberinterstate/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

type UDPpacket struct {

	//Addr net.Addr
	Client *BClient

	//Data []byte
	Envl transport.Envelope
}

// ------------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) StartUDP() error {

	conn, err := net.ListenPacket(srv.NetwStr, srv.AddrStr)
	if err != nil {
		//return fmt.Errorf("socket err: %w", err)
		return err
	}
	srv.PacketConn = conn

	srv.SendChan = make(chan UDPpacket, 50)
	srv.RecvChan = make(chan UDPpacket, 50)

	share.EventLogAdd("StartUDP", "server started", srv.NetwStr, srv.AddrStr, "Version 0.6")

	// -----------------------------------------------------------------------------
	// graceful shutdown

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown

		share.EventLogAdd("StartUDP", "got interrupt signal. shutdown")

		srv.StopUDP()
	}()

	// -----------------------------------------------------------------------------

	go srv.HandleReadUDP()
	go srv.HandleWriteUDP()

	// -----------------------------------------------------------------------------

	/*
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
	*/

	//srv.WaitUDP()

	return nil
}

func (srv *TServer) StopUDP() {

	share.EventLogAdd("Stop", "call server stop")
	close(srv.wait_ch)
	srv.PacketConn.Close()

	// --------------------------------------------------------------------------------------------------------

	/*
		share.EventLogAdd("Stop", "close all connections")

		// close all clients
		srv.NextMU.RLock()
		for _, c := range srv.Clients {
			c.ClientClose()
		}
		srv.NextMU.RUnlock()
	*/

	// --------------------------------------------------------------------------------------------------------

	//srv.removeSocket()

	share.EventLogAdd("StopUDP", "server stop with Exit(0)")
	os.Exit(0)
}

func (srv *TServer) WaitUDP() {

	select {
	case <-srv.wait_ch:
		fmt.Println("WaitUDP", "exit")
		break

	}
}

// ------------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) HandleReadUDP() {

	share.EventLogAdd("HandleReadUDP", "server ", srv.NetwStr, srv.AddrStr)

	buf := make([]byte, 4096)

	for {

		_ = srv.PacketConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))

		n, addr, err := srv.PacketConn.ReadFrom(buf)
		if err != nil {
			// if it timeout
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				//fmt.Println("SetReadDeadline timeout. continue.")
				continue
			}
			// if socket closed
			if errors.Is(err, net.ErrClosed) {
				fmt.Println("HandleReadUDP", "socket is closed. return.")
				return
			}

			fmt.Println("HandleReadUDP", "UDP read err:", err.Error())
			continue
		}

		// buf will be rewrite on next iteration
		dataCopy := make([]byte, n)
		copy(dataCopy, buf[:n])

		// ------------------------------------------------------------------------------------------------------------

		//fmt.Println()
		//fmt.Println("HandleReadUDP", "read data=", dataCopy)

		var envl transport.Envelope
		envl = envl.Decode(dataCopy)

		// ------------------------------------------------------------------------------------------------------------

		client := &BClient{

			PacketConn: srv.PacketConn, // net.PacketConn // for udp
			NetAddr:    addr,           // net.Addr       // for udp

			Server: srv,
		}

		srv.addClient(client)

		// ------------------------------------------------------------------------------------------------------------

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

		select {
		case <-srv.wait_ch:
			fmt.Println("HandleReadUDP", "return")
			return
		//case srv.RecvChan <- UDPpacket{Addr: addr, Envl: envl}:
		case srv.RecvChan <- UDPpacket{Client: client, Envl: envl}:
		default:
			fmt.Println("HandleReadUDP", "Attention: queue is full. packet refused")

		}

	}

}

// ------------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) HandleWriteUDP() {

	share.EventLogAdd("HandleWriteUDP", "server ", srv.NetwStr, srv.AddrStr)

	for {
		select {
		case <-srv.wait_ch:
			fmt.Println("HandleWriteUDP", "return")
			return
		case pkt := <-srv.SendChan:

			envl := pkt.Envl

			// ---------------------------------------------------------------------------------------------------

			_ = srv.PacketConn.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))

			//fmt.Println()
			//fmt.Println("HandleWriteUDP", "WriteTo", pkt)

			//bts := pkt.Envl.Encode()

			_, err := srv.PacketConn.WriteTo(envl.Encode(), pkt.Client.NetAddr)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					fmt.Println("HandleWriteUDP", "socket is closed. return.")
					return
				}

				fmt.Println("HandleWriteUDP", "UDP write err:", err.Error(), " Addr:", pkt.Client.NetAddr)
			}

		}
	}

}

// func (srv *TServer) SendUDP(addr net.Addr, data []byte) bool {
func (srv *TServer) SendUDP(client *BClient, envl transport.Envelope) bool {

	//fmt.Println("SendUDP", "envl=", envl)

	// ---------------------------------------------------------------------------------------------------
	// ONENVELOPEWRITE
	// OnEnvelopeWrite func(*BClient, *Envelope)

	for _, fn := range srv.OnEnvelopeWrite {
		fn(client, &envl)
	}

	// ---------------------------------------------------------------------------------------------------

	select {
	//case srv.SendChan <- UDPpacket{Addr: c.NetAddr, Envl: envl}:
	case srv.SendChan <- UDPpacket{Client: client, Envl: envl}:
		return true
	default:
		return false // queue if full
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------------
