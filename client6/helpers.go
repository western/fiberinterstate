package client6

import (
	//share "github.com/western/sockets/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------------

func (clt *TClient) ON(evId int, infc interface{}) {

	switch evId {
	case ServerConnect:

		fn := infc.(func(*TClient))

		clt.OnServerConnect = append(clt.OnServerConnect, fn)
	case ServerRead:

		fn := infc.(func(*TClient, transport.Envelope))

		clt.OnServerRead = append(clt.OnServerRead, fn)
	case ServerDisconnect:

		fn := infc.(func(*TClient))

		clt.OnServerDisconnect = append(clt.OnServerDisconnect, fn)
	case ServerError:

		fn := infc.(func(*TClient, error))

		clt.OnServerError = append(clt.OnServerError, fn)
	case PreServerConnect:

		fn := infc.(func(*TClient))

		clt.PreServerConnect = append(clt.PreServerConnect, fn)
	case PreServerRead:

		fn := infc.(func(*TClient, transport.Envelope, chan struct{}))

		clt.PreServerRead = append(clt.PreServerRead, fn)
	case EnvelopeRead:

		fn := infc.(func(*TClient, *transport.Envelope))

		clt.OnEnvelopeRead = append(clt.OnEnvelopeRead, fn)
	case EnvelopeWrite:

		fn := infc.(func(*TClient, *transport.Envelope))

		clt.OnEnvelopeWrite = append(clt.OnEnvelopeWrite, fn)
	}

}

// ------------------------------------------------------------------------------------------------------------------------------------

// MessageMU     sync.RWMutex
// MessageID int

func (clt *TClient) GetMessageID() int {

	clt.MessageMU.Lock()
	clt.MessageID++
	clt.MessageMU.Unlock()

	return clt.MessageID
}

// ------------------------------------------------------------------------------------------------------------------------------------

func (clt *TClient) PutToOutbox(envl transport.Envelope) {

	// ---------------------------------------------------------------------------------------------------
	// ONENVELOPEWRITE
	// OnEnvelopeWrite func(*TClient, *Envelope)

	for _, fn := range clt.OnEnvelopeWrite {
		fn(clt, &envl)
	}

	// ---------------------------------------------------------------------------------------------------

	if clt.NetwStr == "udp" {

		clt.SendChan <- envl

	} else {

		if err := clt.Encoder.Encode(envl); err != nil {
			//share.EventLogAdd("PutToOutbox", "encode err", err.Error())
			return
		}
	}

}
