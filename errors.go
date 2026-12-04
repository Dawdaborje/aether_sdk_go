package aethersdk

import "encoding/json"

type ErrorKind string

const (
	KindCapability     ErrorKind = "capability"
	KindModel          ErrorKind = "model"
	KindInvalidRequest ErrorKind = "invalid_request"
	KindNotImplemented ErrorKind = "not_implemented"
	KindUnknownCommand ErrorKind = "unknown_command"
	KindDatabase       ErrorKind = "database"
	KindKernel         ErrorKind = "kernel"
	KindJSON           ErrorKind = "json"
	KindHost           ErrorKind = "host"
	KindMessage        ErrorKind = "message"
)

// Error describes a kernel failure or a message intended for the caller.
type Error struct {
	Kind    ErrorKind
	Message string
}

func (e *Error) Error() string {
	switch e.Kind {
	case KindCapability:
		return "not allowed: " + e.Message
	case KindInvalidRequest:
		return "invalid request: " + e.Message
	case KindNotImplemented:
		return "not available in this kernel: " + e.Message
	case KindUnknownCommand:
		return "unknown kernel command: " + e.Message
	case KindDatabase:
		return "database error: " + e.Message
	case KindJSON:
		return "JSON error: " + e.Message
	case KindHost:
		return "could not reach the kernel: " + e.Message
	default:
		return e.Message
	}
}
func (e *Error) Or(fallback string) error {
	if e.Kind == KindMessage {
		return e
	}
	return MessageError(fallback)
}
func MessageError(message string) *Error { return &Error{Kind: KindMessage, Message: message} }
func Msg(message string) error           { return MessageError(message) }

// UserErrorPrefix matches the marker the Aether plugin runtime uses for caller-facing errors.
const UserErrorPrefix = "aether:user-error:"

// Empty is a handler input that accepts and ignores any JSON value.
type Empty struct{}

func (*Empty) UnmarshalJSON([]byte) error { return nil }

// RunHandler decodes one handler's JSON input and returns its JSON output.
func RunHandler[I, O any](input []byte, handler func(I) (O, error)) ([]byte, error) {
	var value I
	if len(input) != 0 && string(input) != "null" {
		if err := json.Unmarshal(input, &value); err != nil {
			return nil, MessageError("invalid input: " + err.Error())
		}
	}
	output, err := handler(value)
	if err != nil {
		var sdk *Error
		if okAs(err, &sdk) && sdk.Kind == KindMessage {
			return nil, &Error{Kind: KindMessage, Message: UserErrorPrefix + sdk.Message}
		}
		return nil, err
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		return nil, &Error{Kind: KindJSON, Message: err.Error()}
	}
	return encoded, nil
}
