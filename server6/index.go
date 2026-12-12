package server6

import (
	"errors"
)

// ------------------------------------------------------------------------------------------------------------------------------------

func InitServer(netw_str, addr_str string) (*TServer, error) {

	if len(netw_str) == 0 {
		return nil, errors.New("netw is empty")
	}

	if len(addr_str) == 0 {
		return nil, errors.New("addr is empty")
	}

	return &TServer{
		NetwStr: netw_str,
		AddrStr: addr_str,

		wait_ch: make(chan struct{}),

		Clients: make(map[int]*BClient),
	}, nil
}

// ------------------------------------------------------------------------------------------------------------------------------------

func (srv *TServer) Start() error {

	var err error

	switch srv.NetwStr {
	case "unix", "tcp":
		err = srv.StartUnixTcp()
	case "udp":
		err = srv.StartUDP()

	}

	if err != nil {
		return err
	}

	return nil
}
