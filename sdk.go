// Package aethersdk provides Go APIs for Aether plugins.
package aethersdk

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type Value = any

// HostCommand calls the Extism host function with the kernel's JSON request envelope.
// The request is {"command":"...","payload":{...}} and the result is a JSON reply.
type HostCommand func(context.Context, string) (string, error)

// Client is one plugin's SDK connection. Create one per plugin instance or test.
type Client struct {
	host          HostCommand
	Log           *Logger
	DB            *Database
	Cache         *Cache
	Storage       *Storage
	Files         *Files
	Media         *Media
	HTTP          *HTTP
	Communication *Communication
	Scheduler     *Scheduler
	Parallel      *Parallel
	Notify        *Notify
	Events        *Events
	Realtime      *Realtime
	SFU           *SFU
	Bridge        *Bridge
	Plugins       *Plugins
	Context       *CallContext
	I18n          *I18n
	Settings      *Settings
	History       *History
	Import        *Import
	Export        *Export
	Report        *Report
	AI            *AI
	OCR           *OCR
	Mail          *Mail
	Records       *Records
}

// New creates a client backed by the supplied host command function.
func New(host HostCommand) *Client {
	c := &Client{host: host}
	c.Log = &Logger{}
	c.DB = &Database{c}
	c.Cache = &Cache{c}
	c.Storage = &Storage{c}
	c.Files = &Files{c}
	c.Media = &Media{c}
	c.HTTP = &HTTP{c}
	c.Communication = &Communication{c}
	c.Scheduler = &Scheduler{c}
	c.Parallel = &Parallel{c}
	c.Notify = &Notify{c}
	c.Events = &Events{c}
	c.Realtime = &Realtime{c}
	c.SFU = &SFU{c}
	c.Bridge = &Bridge{c}
	c.Plugins = &Plugins{c}
	c.Context = &CallContext{c}
	c.I18n = &I18n{c}
	c.Settings = &Settings{c}
	c.History = &History{c}
	c.Import = &Import{c}
	c.Export = &Export{c}
	c.Report = &Report{c}
	c.AI = &AI{c}
	c.OCR = &OCR{c}
	c.Mail = &Mail{c}
	c.Records = &Records{c}
	return c
}

// Call sends an SDK or kernel command. It is available for commands without a helper yet.
func (c *Client) Call(ctx context.Context, command string, payload any) (json.RawMessage, error) {
	if c == nil || c.host == nil {
		return nil, &Error{Kind: KindHost, Message: "no host command function was configured"}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	request, err := json.Marshal(map[string]any{"command": command, "payload": payload})
	if err != nil {
		return nil, &Error{Kind: KindJSON, Message: err.Error()}
	}
	attempts := 1
	if isWrite(command) {
		attempts = 5
	}
	var last error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return nil, &Error{Kind: KindHost, Message: err.Error()}
		}
		response, err := c.host(ctx, string(request))
		if err != nil {
			return nil, &Error{Kind: KindHost, Message: err.Error()}
		}
		var reply json.RawMessage
		if err := json.Unmarshal([]byte(response), &reply); err != nil {
			return nil, &Error{Kind: KindJSON, Message: err.Error()}
		}
		if err := checkReply(reply); err != nil {
			if isWrite(command) && isConflict(err) {
				last = err
				continue
			}
			return nil, err
		}
		return reply, nil
	}
	if last != nil {
		return nil, last
	}
	return nil, &Error{Kind: KindHost, Message: "no answer"}
}

func isWrite(command string) bool {
	switch command {
	case "db::create", "db::update", "db::delete", "db::increment", "db::upsert", "db::relate", "db::unrelate", "db::mutate", "db::transaction":
		return true
	default:
		return false
	}
}
func isConflict(err error) bool {
	e, ok := err.(*Error)
	return ok && e.Kind == KindDatabase && (strings.Contains(e.Message, "Transaction conflict") || strings.Contains(e.Message, "can be retried"))
}
func checkReply(raw json.RawMessage) error {
	var r map[string]json.RawMessage
	if err := json.Unmarshal(raw, &r); err != nil {
		return &Error{Kind: KindJSON, Message: err.Error()}
	}
	if okRaw, ok := r["ok"]; ok {
		var success bool
		if json.Unmarshal(okRaw, &success) == nil && success {
			return nil
		}
	}
	var message, kind string
	if json.Unmarshal(r["error"], &message) == nil && json.Unmarshal(r["kind"], &kind) == nil && kind != "" {
		ekind := ErrorKind(kind)
		switch kind {
		case "capability":
			ekind = KindCapability
		case "model":
			ekind = KindModel
		case "invalid_payload":
			ekind = KindInvalidRequest
		case "not_implemented":
			ekind = KindNotImplemented
		case "unknown_command":
			ekind = KindUnknownCommand
		case "db":
			ekind = KindDatabase
		case "denied", "refused":
			ekind = KindMessage
		}
		return &Error{Kind: ekind, Message: message}
	}
	return nil
}

func data(raw json.RawMessage) json.RawMessage {
	var r struct {
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(raw, &r)
	return r.Data
}
func decode[T any](raw json.RawMessage) (T, error) {
	var value T
	if len(raw) == 0 || string(raw) == "null" {
		return value, nil
	}
	err := json.Unmarshal(raw, &value)
	if err != nil {
		return value, &Error{Kind: KindJSON, Message: err.Error()}
	}
	return value, nil
}
func callData[T any](ctx context.Context, c *Client, command string, payload any) (T, error) {
	raw, err := c.Call(ctx, command, payload)
	if err != nil {
		var zero T
		return zero, err
	}
	return decode[T](data(raw))
}
func userError(err error, fallback string) error {
	var sdk *Error
	if okAs(err, &sdk) && sdk.Kind == KindMessage {
		return err
	}
	return MessageError(fallback)
}
func okAs(err error, target **Error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			break
		}
		err = u.Unwrap()
	}
	return false
}
func requireData(raw json.RawMessage, description string) (json.RawMessage, error) {
	value := data(raw)
	if len(value) == 0 {
		return nil, &Error{Kind: KindKernel, Message: fmt.Sprintf("the kernel did not return %s", description)}
	}
	return value, nil
}
