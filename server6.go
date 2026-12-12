package fiberinterstate

import (
	"fmt"
	"strings"

	server "github.com/western/fiberinterstate/server6"
	transport "github.com/western/fiberinterstate/transport6"
	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
)

func NewIPCServer(cfg Config) {

	EventLogAdd("NewIPCServer", "server_start", "starting")

	EventLogAdd("NewIPCServer", "Start", "connect to badger")
	bh, err := ConnectToBadger(cfg.BadgerDirectory)
	if err != nil {
		panic(err)
	}
	cfg.BadgerHandler = bh

	Dbse.Badger = bh
	Dbse.BadgerEnable = true

	// -----------------------------------------------------------------------

	spath := socketPath()

	//EventLogAdd("NewIPCServer", "init spath=", spath)

	srv, err := server.InitServer("unix", spath)
	if err != nil {
		panic(err)
	}

	//srv.ON(server.ClientConnect, handleClientConnect)

	srv.ON(server.ClientRead, handleClientRead)

	err = srv.Start()
	if err != nil {
		panic(err)
	}

	fmt.Println("NewIPCServer exit")
}

// -------------------------------------------------------------------------------------------------------------------------------

/*
func handleClientConnect(c *server.BClient) {

    EventLogAdd("handleClientConnect", "event")

}
*/

func handleClientRead(c *server.BClient, envl transport.Envelope) {

	//EventLogAdd("handleClientRead", "event envl.Type=", envl.Type)

	if envl.Type == "request" {

		var req transport.Request
		req = req.Decode(envl.Payload)

		//EventLogAdd("handleClientRead", req.Command, " req=", fmt.Sprintf("%#v=", req))

		if req.Command == "GET" {

			ret, err := BadgerGetOne(string(req.Body))

			if err != nil {
				panic(err)
			}

			//fmt.Println("ret=", ret)

			//EventLogAdd("handleClientRead", req.Command, " ret=", string(ret))

			resp := transport.Response{
				ID:   req.ID,
				Body: ret,
			}

			//EventLogAdd("handleClientRead", req.Command, "Send Response ", fmt.Sprintf("%#v=", resp))

			c.PutToOutbox(resp.ToEnvelope("response"))
		}

		if req.Command == "SET" {

			text_command := strings.Split(string(req.Body), ":")

			//EventLogAdd("handleClientRead", req.Command, " text_command=", text_command[0], text_command[1])

			BadgerSet(text_command[0], text_command[1])

			resp := transport.Response{
				ID: req.ID,
			}

			//EventLogAdd("handleClientRead", req.Command, "Send Response ", fmt.Sprintf("%#v=", resp))

			c.PutToOutbox(resp.ToEnvelope("response"))

		}

		if req.Command == "DEL" {

			BadgerDel(string(req.Body))

			resp := transport.Response{
				ID: req.ID,
			}

			//EventLogAdd("handleClientRead", req.Command, "Send Response ", fmt.Sprintf("%#v=", resp))

			c.PutToOutbox(resp.ToEnvelope("response"))
		}
	}

}
