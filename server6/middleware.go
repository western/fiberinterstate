package server6

import (
	//"fmt"
	"io"
	//"time"

	//share "github.com/western/sockets/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

/*
PreClientConnect []func(*BClient)
PreClientRead    []func(*BClient, transport.Envelope)
*/

func (srv *TServer) MiddlewareProcessing(client *BClient) {

	cnt := len(srv.PreClientConnect)

	if cnt != len(srv.PreClientRead) {
		panic("List of PreClientConnect should be equal PreClientRead count")
	}

	// ---------------------------------------------------------------------------------------------------
	// for every MIDDLEWARE
	// we should run isolate MiddlewareHandleRead and MiddlewareHandleWrite

	for i := range cnt {

		fn := srv.PreClientConnect[i]

		fn(client)

		middleware_wait_ch := make(chan struct{})

		fn2 := srv.PreClientRead[i]

		go srv.MiddlewareHandleRead(client, fn2, middleware_wait_ch)
		go srv.MiddlewareHandleWrite(client, middleware_wait_ch)

		select {
		case <-middleware_wait_ch:
			//share.EventLogAdd("MiddlewareProcessing", "middleware_wait_ch closed, NEXT middleware")
			break

		}
	}

	//share.EventLogAdd("MiddlewareProcessing", "all middlewares exit")

}

// ------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) MiddlewareHandleRead(client *BClient, fn2 func(*BClient, transport.Envelope, chan struct{}), middleware_wait_ch chan struct{}) {

	for {

		var envl transport.Envelope

		err := client.Decoder.Decode(&envl)
		if err != nil {
			if err == io.EOF {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTDISCONNECT
				// OnClientDisconnect func(*BClient)

				/*
					for _, fn := range srv.OnClientDisconnect {
						fn(client)
					}
				*/

				// ---------------------------------------------------------------------------------------------------

				//share.EventLogAdd("HandleRead", "client disconnected. yyy")
				//srv.removeClient(client)

			} else {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTERROR
				// OnClientError func(*BClient, error)

				/*
					for _, fn := range srv.OnClientError {
						fn(client, err)
					}
				*/

				//share.EventLogAdd("HandleRead", "decode error", err.Error())
			}
			return
		}

		//share.EventLogAdd("HandleRead", "get envelope=", envl.Type)

		// ---------------------------------------------------------------------------------------------------
		// ONCLIENTREAD
		// OnClientRead func(*BClient, Envelope)

		/*
			for _, fn := range srv.OnClientRead {
				fn(client, envl)
			}
		*/

		fn2(client, envl, middleware_wait_ch)

		// ---------------------------------------------------------------------------------------------------

		select {
		case <-middleware_wait_ch:
			//share.EventLogAdd("MiddlewareHandleRead", "middleware_wait_ch closed, NEXT middleware")
			return
		default:

		}

	}
}

func (srv *TServer) MiddlewareHandleWrite(client *BClient, middleware_wait_ch chan struct{}) {

	for {

		select {
		case resp := <-client.Outbox:

			if err := client.Encoder.Encode(resp); err != nil {

				// ---------------------------------------------------------------------------------------------------
				// ONCLIENTERROR
				// OnClientError func(*BClient, error)

				/*
					for _, fn := range srv.OnClientError {
						fn(client, err)
					}
				*/

				//share.EventLogAdd("HandleWrite", "encode error", err.Error())
				return
			}

		case <-middleware_wait_ch:
			//share.EventLogAdd("MiddlewareHandleWrite", "middleware_wait_ch closed, NEXT middleware")
			return
		default:

		}
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------------
