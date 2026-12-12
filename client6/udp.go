package client6

import (
	//"fmt"
	"net"
	"time"

	share "github.com/western/fiberinterstate/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

func (clt *TClient) StartUDP() error {

	// net.Dial
	// Known networks are "tcp", "tcp4" (IPv4-only), "tcp6" (IPv6-only),
	// "udp", "udp4" (IPv4-only), "udp6" (IPv6-only), "ip", "ip4" (IPv4-only), "ip6" (IPv6-only), "unix", "unixgram" and "unixpacket".

	//conn, err := net.Dial("udp", "127.0.0.1:8080")
	conn, err := net.Dial(clt.NetwStr, clt.AddrStr)
	if err != nil {
		return err
	}
	clt.Conn = conn
	//defer conn.Close()

	//clt.RecvChan = make(chan transport.Envelope, 100)
	clt.SendChan = make(chan transport.Envelope, 100)

	//conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	//conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))

	//fmt.Println("start StartUDP", clt.NetwStr, clt.AddrStr)

	// ---------------------------------------------------------------------------------------------------
	// MIDDLEWARE

	//clt.MiddlewareProcessingUDP()

	// ---------------------------------------------------------------------------------------------------
	// ONSERVERCONNECT
	// OnServerConnect []func(*TClient)

	for _, fn := range clt.OnServerConnect {
		fn(clt)
	}
	// ---------------------------------------------------------------------------------------------------

	// read
	go func() {

		buf := make([]byte, 4096)

		for {

			n, err := conn.Read(buf)
			if err != nil {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERERROR
				// OnServerError []func(*TClient, error)

				for _, fn := range clt.OnServerError {
					fn(clt, err)
				}

				// exit on connection close
				return
			}

			data := make([]byte, n)
			copy(data, buf[:n])

			//fmt.Println()
			//fmt.Println("read data=", data)

			var envl transport.Envelope
			envl = envl.Decode(data)

			//fmt.Println()
			//fmt.Println("read envelope=", fmt.Sprintf("%#v=", envl))

			// ---------------------------------------------------------------------------------------------------
			// ONSERVERREAD
			// OnServerRead []func(*TClient, transport.Envelope)

			for _, fn := range clt.OnServerRead {
				fn(clt, envl)
			}

			// ---------------------------------------------------------------------------------------------------

			/*
				select {
				case clt.RecvChan <- envl:
				default:

				}
			*/
		}
	}()

	// write
	go func() {

		for envl := range clt.SendChan {

			dta := envl.Encode()

			//fmt.Println()
			//fmt.Println("write data=", fmt.Sprintf("%#v=", envl))

			_, err := conn.Write(dta)
			if err != nil {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERERROR
				// OnServerError []func(*TClient, error)

				for _, fn := range clt.OnServerError {
					fn(clt, err)
				}

				// ---------------------------------------------------------------------------------------------------

				//fmt.Println("conn.Write err=", err)

			}

		}
	}()

	// main nonblock cycle
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {

		// nonblock read
		//select {
		//case envl := <-clt.RecvChan:

		//var envl transport.Envelope
		//envl = envl.Decode(dta)

		//fmt.Printf("receive message: %s\n", string(dta))

		// ---------------------------------------------------------------------------------------------------
		// ONSERVERREAD
		// OnServerRead []func(*TClient, transport.Envelope)

		/*
			for _, fn := range clt.OnServerRead {
				fn(clt, envl)
			}
		*/

		// ---------------------------------------------------------------------------------------------------

		//default:
		// no messages
		//}

		select {
		case <-clt.wait_ch:
			share.EventLogAdd("Stop", "ticker to stop")
			return nil
		}

	}

	return nil
}
