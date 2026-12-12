package client6

import (
	"errors"
)

// ------------------------------------------------------------------------------------------------------------------------------------------

func InitClient(netw_str, addr_str string) (*TClient, error) {

	if len(netw_str) == 0 {
		return nil, errors.New("NetwStr is empty")
	}
	if len(addr_str) == 0 {
		return nil, errors.New("AddrStr is empty")
	}

	return &TClient{

		NetwStr: netw_str,
		AddrStr: addr_str,

		wait_ch: make(chan struct{}),
	}, nil
}

// ------------------------------------------------------------------------------------------------------------------------------------------

func (clt *TClient) Start() error {

	var err error

	switch clt.NetwStr {
	case "unix", "tcp":
		err = clt.StartUnixTcp()
	case "udp":
		err = clt.StartUDP()
	}

	if err != nil {
		return err
	}

	return nil
}

// ------------------------------------------------------------------------------------------------------------------------------------------
