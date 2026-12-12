package client6

import (
	//"fmt"
	"io"

	//share "github.com/western/sockets/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

func (clt *TClient) MiddlewareProcessing() {

	cnt := len(clt.PreServerConnect)

	if cnt != len(clt.PreServerRead) {
		panic("List of PreServerConnect should be equal PreServerRead count")
	}

	// ---------------------------------------------------------------------------------------------------
	// for every MIDDLEWARE
	// we should run isolate MiddlewareHandleRead

	for i := range cnt {

		fn := clt.PreServerConnect[i]

		fn(clt)

		middleware_wait_ch := make(chan struct{})

		fn2 := clt.PreServerRead[i]

		go clt.MiddlewareHandleRead(fn2, middleware_wait_ch)

		select {
		case <-middleware_wait_ch:
			//share.EventLogAdd("MiddlewareProcessing", "middleware_wait_ch closed, NEXT middleware")
			break

		}
	}

	//share.EventLogAdd("MiddlewareProcessing", "all middlewares exit")

}

func (clt *TClient) MiddlewareHandleRead(fn2 func(*TClient, transport.Envelope, chan struct{}), middleware_wait_ch chan struct{}) {

	for {

		var envl transport.Envelope

		err := clt.Decoder.Decode(&envl)
		if err != nil {
			if err == io.EOF {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERDISCONNECT
				// OnServerDisconnect []func(*TClient)

				/*
					for _, fn := range clt.OnServerDisconnect {
						fn(clt)
					}
				*/

				// ---------------------------------------------------------------------------------------------------

				//share.EventLogAdd("MiddlewareHandleRead", "client disconnected. jjj")
				//srv.removeClient(client)

				clt.Stop()

			} else {

				// ---------------------------------------------------------------------------------------------------
				// ONSERVERERROR
				// OnServerError []func(*TClient, error)

				/*
					for _, fn := range clt.OnServerError {
						fn(clt, err)
					}
				*/

				//share.EventLogAdd("MiddlewareHandleRead", "decode error", err.Error())
			}
			return
		}

		//share.EventLogAdd("MiddlewareHandleRead", "got envl.Type=", envl.Type)

		// ---------------------------------------------------------------------------------------------------
		// ONSERVERREAD
		// OnServerRead []func(*TClient, transport.Envelope)

		/*
			for _, fn := range clt.OnServerRead {
				fn(clt, envl)
			}
		*/

		fn2(clt, envl, middleware_wait_ch)

		// ---------------------------------------------------------------------------------------------------

		select {
		case <-middleware_wait_ch:
			//share.EventLogAdd("MiddlewareHandleRead", "middleware_wait_ch closed, NEXT middleware")
			return
		default:
			//share.EventLogAdd("MiddlewareHandleRead", "middleware_wait_ch closed, NEXT middleware")
		}

	}

}
