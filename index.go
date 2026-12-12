package fiberinterstate

import (
	//"fmt"
	"context"

	transport "github.com/western/fiberinterstate/transport6"

	badger "github.com/dgraph-io/badger/v4"
	"github.com/gofiber/fiber/v3"
)

type Config struct {
	App *fiber.App

	BadgerDirectory string

	BadgerHandler *badger.DB

	LogEnable bool
}

// Link to Config
var FiberInterstateConfig Config

var MasterPID int
var Children_pids []int

// Middleware constructor
func New(config ...Config) func(fiber.Ctx) {

	cfg := Config{}
	if len(config) > 0 {
		cfg = config[0]
	}

	if cfg.App == nil {
		panic("fiberinterstate Config.App is mandatory param")
	}

	if cfg.BadgerDirectory == "" {
		panic("fiberinterstate Config.BadgerDirectory is mandatory param")
	}

	FiberInterstateConfig = cfg

	cfg.App.Hooks().OnListen(func(listenData fiber.ListenData) error {
		if listenData.Prefork {

			MasterPID = listenData.PID
			Children_pids = listenData.ChildPIDs
		}
		return nil
	})

	if !fiber.IsChild() {

		go NewIPCServer(cfg)

	} else {

		NewIPCClient()
	}

	// Return middleware
	return func(c fiber.Ctx) {
		c.Next()
	}
}

// --------------------------------------------------------------------------------------------------------------------------------------
// Storage signature

/*
func New(config ...Config) Storage
func NewFromConnection(db *badger.DB, config ...Config) *Storage

func (s *Storage) Get(key string) ([]byte, error)
func (s *Storage) GetWithContext(ctx context.Context, key string) ([]byte, error)
func (s *Storage) Set(key string, val []byte, exp time.Duration) error
func (s *Storage) SetWithContext(ctx context.Context, key string, val []byte, exp time.Duration) error
func (s *Storage) Delete(key string) error
func (s *Storage) DeleteWithContext(ctx context.Context, key string) error
func (s *Storage) Reset() error
func (s *Storage) ResetWithContext(ctx context.Context) error

func (s *Storage) Close() error
func (s *Storage) Conn() *badger.DB
*/

// --------------------------------------------------------------------------------------------------------------------------------------

// Get get value by key
func Get(key string) (string, error) {

	if fiber.IsChild() {

		EventLogAdd("FI", "Get", "CHILD", key)

		req := transport.Request{
			ID:      CLT.GetMessageID(),
			Command: "GET",
			Body:    []byte(key),
		}

		bytes_arr, _ := ClientImmediateRequest2(context.Background(), req.ToEnvelope("request"))

		return string(bytes_arr), nil

	} else {

		EventLogAdd("FI", "Get", "MASTER", key)

		bytes_arr, err := BadgerGetOne(key)

		return string(bytes_arr), err
	}
}

// GetWithContext get value by key, aborting if ctx is already done.
func GetWithContext(ctx context.Context, key string) (string, error) {

	if err := ctx.Err(); err != nil {
		return "", err
	}

	return Get(key)
}

// --------------------------------------------------------------------------------------------------------------------------------------

// Set value
func Set(key, val string) error {

	if fiber.IsChild() {

		EventLogAdd("FI", "Set", "CHILD", key)

		req := transport.Request{
			ID:      CLT.GetMessageID(),
			Command: "SET",
			Body:    []byte(key + ":" + val),
		}

		_, err := ClientImmediateRequest2(context.Background(), req.ToEnvelope("request"))

		return err

	} else {

		EventLogAdd("FI", "Set", "MASTER", key)

		return BadgerSet(key, val)
	}

}

// SetWithContext set value, aborting if ctx is already done.
func SetWithContext(ctx context.Context, key, val string) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	return Set(key, val)

}

// --------------------------------------------------------------------------------------------------------------------------------------

// Delete key
func Delete(key string) error {

	if fiber.IsChild() {

		EventLogAdd("FI", "Delete", "CHILD", key)

		req := transport.Request{
			ID:      CLT.GetMessageID(),
			Command: "DEL",
			Body:    []byte(key),
		}

		_, err := ClientImmediateRequest2(context.Background(), req.ToEnvelope("request"))

		return err

	} else {

		EventLogAdd("FI", "Delete", "MASTER", key)

		return BadgerDel(key)
	}

}

// DeleteWithContext delete key, aborting if ctx is already done.
func DeleteWithContext(ctx context.Context, key string) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	return Delete(key)

}

// --------------------------------------------------------------------------------------------------------------------------------------
