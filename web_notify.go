package aethersdk

import (
	"context"
	"encoding/base64"
	"encoding/json"
)

type HTTP struct{ c *Client }
type Request struct {
	client  *Client
	payload map[string]any
}
type Response struct {
	Status     int               `json:"status"`
	OK         bool              `json:"ok"`
	Headers    map[string]string `json:"headers"`
	Body       *string           `json:"body"`
	BodyBase64 *string           `json:"body_base64"`
}

func (s *HTTP) Request(method, url string) *Request {
	return &Request{client: s.c, payload: map[string]any{"method": method, "url": url}}
}
func (s *HTTP) Get(url string) *Request    { return s.Request("GET", url) }
func (s *HTTP) Post(url string) *Request   { return s.Request("POST", url) }
func (s *HTTP) Put(url string) *Request    { return s.Request("PUT", url) }
func (s *HTTP) Patch(url string) *Request  { return s.Request("PATCH", url) }
func (s *HTTP) Delete(url string) *Request { return s.Request("DELETE", url) }
func (r *Request) Header(name, value string) *Request {
	h, ok := r.payload["headers"].(map[string]any)
	if !ok {
		h = map[string]any{}
		r.payload["headers"] = h
	}
	h[name] = value
	return r
}
func (r *Request) JSON(value any) *Request    { r.payload["json"] = value; return r }
func (r *Request) Body(value string) *Request { r.payload["body"] = value; return r }
func (r *Request) Bytes(value []byte) *Request {
	r.payload["base64"] = base64.StdEncoding.EncodeToString(value)
	return r
}
func (r *Request) Timeout(seconds uint64) *Request { r.payload["timeout_secs"] = seconds; return r }
func (r *Request) Send(ctx context.Context) (Response, error) {
	var out Response
	x, e := r.client.Call(ctx, "http::request", r.payload)
	if e != nil {
		return out, e
	}
	e = json.Unmarshal(data(x), &out)
	return out, e
}
func (r Response) Text() (string, bool) {
	if r.Body == nil {
		return "", false
	}
	return *r.Body, true
}
func (r Response) Bytes() []byte {
	if r.Body != nil {
		return []byte(*r.Body)
	}
	if r.BodyBase64 != nil {
		b, _ := base64.StdEncoding.DecodeString(*r.BodyBase64)
		return b
	}
	return nil
}
func (r Response) JSONValue(out any) error {
	if r.Body == nil {
		return &Error{Kind: KindKernel, Message: "the answer has no text body"}
	}
	return json.Unmarshal([]byte(*r.Body), out)
}

type NotificationLevel string

const (
	LevelInfo    NotificationLevel = "info"
	LevelSuccess NotificationLevel = "success"
	LevelWarning NotificationLevel = "warning"
	LevelError   NotificationLevel = "error"
)

type Audience any

const (
	AudienceMembers  = "members"
	AudienceEveryone = "everyone"
	AudienceCaller   = "caller"
)

type Notification struct {
	service *Notify
	payload map[string]any
}
type Notify struct{ c *Client }

func (s *Notify) New(title string) *Notification {
	return &Notification{service: s, payload: map[string]any{"title": title, "level": "info", "audience": AudienceMembers}}
}
func (n *Notification) Body(v string) *Notification             { n.payload["body"] = v; return n }
func (n *Notification) Link(v string) *Notification             { n.payload["link"] = v; return n }
func (n *Notification) Level(v NotificationLevel) *Notification { n.payload["level"] = v; return n }
func (n *Notification) Payload(v any) *Notification             { n.payload["payload"] = v; return n }
func (n *Notification) To(v Audience) *Notification             { n.payload["audience"] = v; return n }
func (n *Notification) ExpiresIn(seconds uint64) *Notification {
	n.payload["expires_in_secs"] = seconds
	return n
}
func (n *Notification) Send(ctx context.Context) (string, error) {
	r, e := n.service.c.Call(ctx, "notify::send", n.payload)
	if e != nil {
		return "", e
	}
	var x struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(r, &x)
	if x.ID == "" {
		return "", &Error{Kind: KindKernel, Message: "the kernel did not return the notification's id"}
	}
	return x.ID, nil
}

type Realtime struct{ c *Client }
type Presence struct {
	Users []string `json:"users"`
	Idle  []string `json:"idle"`
}

func (p Presence) Active() []string {
	out := make([]string, 0, len(p.Users))
	for _, u := range p.Users {
		found := false
		for _, i := range p.Idle {
			if i == u {
				found = true
				break
			}
		}
		if !found {
			out = append(out, u)
		}
	}
	return out
}
func (s *Realtime) Publish(ctx context.Context, topic, event string, payload any) (uint64, error) {
	return s.PublishExcept(ctx, topic, event, payload, nil)
}
func (s *Realtime) PublishExcept(ctx context.Context, topic, event string, payload any, exceptUser *string) (uint64, error) {
	p := map[string]any{"topic": topic, "event": event, "payload": payload}
	if exceptUser != nil {
		p["except_user"] = *exceptUser
	}
	r, e := s.c.Call(ctx, "realtime::publish", p)
	if e != nil {
		return 0, e
	}
	var x struct {
		Seq uint64 `json:"seq"`
	}
	_ = json.Unmarshal(r, &x)
	return x.Seq, nil
}
func (s *Realtime) DropMember(ctx context.Context, topic, user string) (uint64, error) {
	r, e := s.c.Call(ctx, "realtime::drop", map[string]any{"topic": topic, "user": user})
	if e != nil {
		return 0, e
	}
	var x struct {
		Dropped uint64 `json:"dropped"`
	}
	_ = json.Unmarshal(r, &x)
	return x.Dropped, nil
}
func (s *Realtime) Presence(ctx context.Context, topic string) ([]string, error) {
	r, e := s.c.Call(ctx, "realtime::presence", map[string]any{"topic": topic})
	if e != nil {
		return nil, e
	}
	var x struct {
		Users []string `json:"users"`
	}
	_ = json.Unmarshal(r, &x)
	return x.Users, nil
}
func (s *Realtime) PresenceState(ctx context.Context, topic string) (Presence, error) {
	r, e := s.c.Call(ctx, "realtime::presence", map[string]any{"topic": topic})
	if e != nil {
		return Presence{}, e
	}
	var p Presence
	e = json.Unmarshal(r, &p)
	return p, e
}

type SFU struct{ c *Client }
type Participant struct {
	User   string `json:"user"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Audio  bool   `json:"audio"`
	Video  bool   `json:"video"`
	Screen bool   `json:"screen"`
	Since  int64  `json:"since"`
}

func (s *SFU) Room(ctx context.Context, room string) ([]Participant, error) {
	r, e := s.c.Call(ctx, "sfu::room", map[string]any{"room": room})
	if e != nil {
		return nil, e
	}
	var x struct {
		Participants []Participant `json:"participants"`
	}
	_ = json.Unmarshal(r, &x)
	return x.Participants, nil
}
func (s *SFU) Mute(ctx context.Context, room, user, kind string) error {
	_, e := s.c.Call(ctx, "sfu::mute", map[string]any{"room": room, "user": user, "kind": kind})
	return e
}
func (s *SFU) Remove(ctx context.Context, room, user, reason string) error {
	_, e := s.c.Call(ctx, "sfu::remove", map[string]any{"room": room, "user": user, "reason": reason})
	return e
}
func (s *SFU) End(ctx context.Context, room, reason string) error {
	_, e := s.c.Call(ctx, "sfu::end", map[string]any{"room": room, "reason": reason})
	return e
}
func (s *SFU) Lock(ctx context.Context, room string, locked bool) error {
	_, e := s.c.Call(ctx, "sfu::lock", map[string]any{"room": room, "locked": locked})
	return e
}
