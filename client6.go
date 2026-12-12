package fiberinterstate

import (
	"context"
	"errors"
	//"fmt"
	"time"

	//share "github.com/western/http-here/v2/internal/fiberinterstate/share6"
	client "github.com/western/fiberinterstate/client6"
	transport "github.com/western/fiberinterstate/transport6"
	//client "github.com/western/http-here/v2/internal/fiberinterstate/client6"
	//transport "github.com/western/http-here/v2/internal/fiberinterstate/transport6"
)

var CLT *client.TClient
var ReceiveEnvelopes chan transport.Envelope

// ----------------------------------------------------------------------------------------------------------------------------

func NewIPCClient() {

	//EventLogAdd("NewIPCClient", "init", "wait server start")

	// wait for SERVER start
	time.Sleep(500 * time.Millisecond)

	ReceiveEnvelopes = make(chan transport.Envelope, 10)

	//EventLogAdd("NewIPCClient", "init", "after wait")

	if CLT != nil {
		EventLogAdd("NewIPCClient", "get exists")
		return
	}

	// -------------------------------------------------------------------

	spath := socketPath()

	//EventLogAdd("NewIPCClient", "create new. spath=", spath)

	clt, err := client.InitClient("unix", spath)
	if err != nil {
		panic(err)
	}
	CLT = clt

	// -------------------------------------------------------------------

	clt.ON(client.ServerRead, handleServerRead)

	// -------------------------------------------------------------------

	err = clt.Start()
	if err != nil {
		//fmt.Println("clt.Start() err=", err)
		//return nil
		return
	}

	//clt.Wait()

	//fmt.Println("NewIPCClient func exit")
	//clt.Stop()

}

func ClientImmediateRequest2(ctx context.Context, envl transport.Envelope) ([]byte, error) {

	ctx, cancel := context.WithTimeout(ctx, time.Duration(3*time.Second))
	defer cancel()

	CLT.PutToOutbox(envl)

	select {

	case envl_income, ok := <-ReceiveEnvelopes:

		if !ok {
			return nil, errors.New("ClientImmediateRequest2: ReceiveEnvelopes is closed")
		}

		//fmt.Println("envl_income=", fmt.Sprintf("%#v", envl_income))

		//fmt.Println(envl_income.ID, "==", envl.ID)

		if envl_income.Type == "response" && envl_income.ID == envl.ID {
			//if envl_income.Type == "response"  {

			var res transport.Response
			res = res.Decode(envl_income.Payload)

			dataBody := make([]byte, len(res.Body))
			copy(dataBody, res.Body)

			//fmt.Println("get Body=", string(dataBody))

			return dataBody, nil
		}

	case <-ctx.Done():

		//fmt.Println("ClientImmediateRequest2: return by ctx timeout")

		return nil, errors.New("ClientImmediateRequest2: return by ctx timeout")

	}

	return nil, nil
}

// ----------------------------------------------------------------------------------------------------------------------------

func handleServerRead(c *client.TClient, envl transport.Envelope) {

	//EventLogAdd("handleServerRead", "event envl.Type=", envl.Type)

	ReceiveEnvelopes <- envl

}
