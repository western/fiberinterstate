package transport6

import (
	"bytes"
	"encoding/gob"
	//"fmt"
)

// ----------------------------------------

type Envelope struct {
	ID   int    //  Request.ID or Response.ID
	Type string // "request" or "response"

	Header  map[string]string
	Payload []byte
}

func NewEnvelope(tp string) *Envelope {

	return &Envelope{
		Type: tp,

		Header: make(map[string]string),
	}
}

func (en *Envelope) HeaderAdd(name, val string) {

	en.Header[name] = val
}

func (en *Envelope) HeaderDel(name string) {

	delete(en.Header, name)
}

func (en *Envelope) Encode() []byte {

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)

	err := enc.Encode(*en)
	if err != nil {
		panic(err)
	}

	return buf.Bytes()
}

func (en Envelope) Decode(bt []byte) Envelope {

	var buf bytes.Buffer
	dec := gob.NewDecoder(&buf)

	_, err := buf.Write(bt)
	if err != nil {
		panic(err)
	}

	var q Envelope
	err = dec.Decode(&q)
	if err != nil {
		panic(err)
	}

	return q
}

// ----------------------------------------

type Request struct {
	ID int

	Command string

	Header map[string]string
	Body   []byte
}

func (wb Request) Encode() []byte {

	var network bytes.Buffer
	enc := gob.NewEncoder(&network)

	err := enc.Encode(wb)
	if err != nil {
		panic(err)
	}

	return network.Bytes()
}

func (wb Request) Decode(bt []byte) Request {

	var network bytes.Buffer
	dec := gob.NewDecoder(&network)

	_, err := network.Write(bt)
	if err != nil {
		panic(err)
	}

	var q Request
	err = dec.Decode(&q)
	if err != nil {
		panic(err)

	}

	return q
}

func (wb Request) ToEnvelope(tp string) Envelope {

	var envl Envelope

	envl.Header = make(map[string]string)
	envl.Type = tp
	envl.Payload = wb.Encode()
	envl.ID = wb.ID

	return envl
}

// ----------------------------------------

type Response struct {
	ID int

	Status string
	Mode   string

	Header map[string]string
	Body   []byte
}

func (wb Response) Encode() []byte {

	var network bytes.Buffer
	enc := gob.NewEncoder(&network)

	err := enc.Encode(wb)
	if err != nil {
		panic(err)
	}

	return network.Bytes()
}

func (wb Response) Decode(bt []byte) Response {

	var network bytes.Buffer
	dec := gob.NewDecoder(&network)

	_, err := network.Write(bt)
	if err != nil {
		panic(err)
	}

	var q Response
	err = dec.Decode(&q)
	if err != nil {
		panic(err)
	}

	return q
}

func (wb Response) ToEnvelope(tp string) Envelope {

	var envl Envelope

	envl.Header = make(map[string]string)
	envl.Type = tp
	envl.Payload = wb.Encode()
	envl.ID = wb.ID

	return envl
}

// ----------------------------------------
