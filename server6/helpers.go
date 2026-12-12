package server6

import (
	"os"

	share "github.com/western/fiberinterstate/share6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) ON(evId int, infc interface{}) {

	switch evId {
	case ClientConnect:

		fn := infc.(func(*BClient))

		srv.OnClientConnect = append(srv.OnClientConnect, fn)
	case ClientRead:

		fn := infc.(func(*BClient, transport.Envelope))

		srv.OnClientRead = append(srv.OnClientRead, fn)
	case ClientDisconnect:

		fn := infc.(func(*BClient))

		srv.OnClientDisconnect = append(srv.OnClientDisconnect, fn)
	case ClientError:

		fn := infc.(func(*BClient, error))

		srv.OnClientError = append(srv.OnClientError, fn)
	case PreClientConnect:

		fn := infc.(func(*BClient))

		srv.PreClientConnect = append(srv.PreClientConnect, fn)
	case PreClientRead:

		fn := infc.(func(*BClient, transport.Envelope, chan struct{}))

		srv.PreClientRead = append(srv.PreClientRead, fn)
	case EnvelopeRead:

		fn := infc.(func(*BClient, *transport.Envelope))

		srv.OnEnvelopeRead = append(srv.OnEnvelopeRead, fn)
	case EnvelopeWrite:

		fn := infc.(func(*BClient, *transport.Envelope))

		srv.OnEnvelopeWrite = append(srv.OnEnvelopeWrite, fn)
	}

}

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) removeSocket() {

	if srv.NetwStr != "unix" {
		return
	}

	if err := os.Remove(srv.AddrStr); err != nil && !os.IsNotExist(err) {

		share.EventLogAdd("removeSocket", "unable to remove socketPath", srv.AddrStr, err.Error())
	}
}

// ------------------------------------------------------------------------------------------------------------------------------------

// MessageMU     sync.RWMutex
// MessageID int

func (srv *TServer) GetMessageID() int {

	srv.MessageMU.Lock()
	srv.MessageID++
	srv.MessageMU.Unlock()

	return srv.MessageID
}

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) addClient(c *BClient) int {
	srv.NextMU.Lock()
	defer srv.NextMU.Unlock()
	srv.NextID++
	c.ID = srv.NextID
	srv.Clients[c.ID] = c
	return c.ID
}

func (srv *TServer) removeClient(c *BClient) {

	srv.NextMU.Lock()

	if _, ok := srv.Clients[c.ID]; ok {
		delete(srv.Clients, c.ID)
	}
	c.ClientClose()

	srv.NextMU.Unlock()
}

func (srv *TServer) clientCount() int {
	srv.NextMU.RLock()
	defer srv.NextMU.RUnlock()
	return len(srv.Clients)
}

// ------------------------------------------------------------------------------------------------------------------------------------
