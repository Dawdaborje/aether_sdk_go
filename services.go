package aethersdk

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

type Cache struct{ c *Client }

func (s *Cache) Get(ctx context.Context, key string) (json.RawMessage, bool, error) {
	raw, err := s.c.Call(ctx, "cache::get", map[string]any{"key": key})
	if err != nil {
		return nil, false, err
	}
	v := data(raw)
	return v, len(v) > 0 && string(v) != "null", nil
}
func (s *Cache) Set(ctx context.Context, key string, value any, ttlSeconds *uint64) error {
	p := map[string]any{"key": key, "value": value}
	if ttlSeconds != nil {
		p["ttl_secs"] = *ttlSeconds
	}
	_, err := s.c.Call(ctx, "cache::set", p)
	return err
}
func (s *Cache) Invalidate(ctx context.Context, key string) (bool, error) {
	return s.remove(ctx, "cache::invalidate", map[string]any{"key": key})
}
func (s *Cache) InvalidatePrefix(ctx context.Context, prefix string) (int, error) {
	return s.removeCount(ctx, "cache::invalidate", map[string]any{"prefix": prefix})
}
func (s *Cache) Clear(ctx context.Context) (int, error) {
	return s.removeCount(ctx, "cache::clear", map[string]any{})
}
func (s *Cache) remove(ctx context.Context, cmd string, p any) (bool, error) {
	n, e := s.removeCount(ctx, cmd, p)
	return n > 0, e
}
func (s *Cache) removeCount(ctx context.Context, cmd string, p any) (int, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return 0, e
	}
	var x struct {
		Removed int `json:"removed"`
	}
	_ = json.Unmarshal(data(r), &x)
	return x.Removed, nil
}

type StorageFile struct {
	Key        string  `json:"key"`
	Size       int64   `json:"size"`
	ModifiedNS *string `json:"modified_ns"`
}
type Storage struct{ c *Client }

func (s *Storage) Write(ctx context.Context, key, text string) error {
	_, e := s.c.Call(ctx, "storage::write", map[string]any{"key": key, "text": text})
	return e
}
func (s *Storage) WriteBytes(ctx context.Context, key string, b []byte) error {
	_, e := s.c.Call(ctx, "storage::write", map[string]any{"key": key, "base64": base64.StdEncoding.EncodeToString(b)})
	return e
}
func (s *Storage) Read(ctx context.Context, key string) (string, bool, error) {
	r, e := s.c.Call(ctx, "storage::read", map[string]any{"key": key})
	if e != nil {
		return "", false, e
	}
	var x struct {
		Text *string `json:"text"`
	}
	_ = json.Unmarshal(data(r), &x)
	if x.Text == nil {
		return "", false, nil
	}
	return *x.Text, true, nil
}
func (s *Storage) ReadBytes(ctx context.Context, key string) ([]byte, bool, error) {
	r, e := s.c.Call(ctx, "storage::read", map[string]any{"key": key, "encoding": "base64"})
	if e != nil {
		return nil, false, e
	}
	var x struct {
		Base64 *string `json:"base64"`
	}
	_ = json.Unmarshal(data(r), &x)
	if x.Base64 == nil {
		return nil, false, nil
	}
	b, e := base64.StdEncoding.DecodeString(*x.Base64)
	if e != nil {
		return nil, false, &Error{Kind: KindKernel, Message: "the kernel sent invalid base64: " + e.Error()}
	}
	return b, true, nil
}
func (s *Storage) Delete(ctx context.Context, key string) error {
	_, e := s.c.Call(ctx, "storage::delete", map[string]any{"key": key})
	return e
}
func (s *Storage) List(ctx context.Context, prefix *string) ([]StorageFile, error) {
	p := map[string]any{}
	if prefix != nil {
		p["prefix"] = *prefix
	}
	return callData[[]StorageFile](ctx, s.c, "storage::list", p)
}

type FileChange struct {
	Watch      string  `json:"watch"`
	Path       string  `json:"path"`
	Event      string  `json:"event"`
	Size       *int64  `json:"size"`
	ModifiedNS *string `json:"modified_ns"`
}

func (f FileChange) FileName() string {
	parts := strings.Split(f.Path, "/")
	return parts[len(parts)-1]
}
func (f FileChange) IsDeleted() bool { return f.Event == "deleted" }

type FileEntry struct {
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	IsDir      bool    `json:"is_dir"`
	Size       int64   `json:"size"`
	ModifiedNS *string `json:"modified_ns"`
}
type Files struct{ c *Client }

func (s *Files) Read(ctx context.Context, path string) (string, bool, error) {
	r, e := s.c.Call(ctx, "fs::read", map[string]any{"path": path})
	if e != nil {
		return "", false, e
	}
	var x struct {
		Text *string `json:"text"`
	}
	_ = json.Unmarshal(data(r), &x)
	if x.Text == nil {
		return "", false, nil
	}
	return *x.Text, true, nil
}
func (s *Files) ReadBytes(ctx context.Context, path string) ([]byte, bool, error) {
	r, e := s.c.Call(ctx, "fs::read", map[string]any{"path": path, "encoding": "base64"})
	if e != nil {
		return nil, false, e
	}
	var x struct {
		Base64 *string `json:"base64"`
	}
	_ = json.Unmarshal(data(r), &x)
	if x.Base64 == nil {
		return nil, false, nil
	}
	b, e := base64.StdEncoding.DecodeString(*x.Base64)
	if e != nil {
		return nil, false, &Error{Kind: KindKernel, Message: e.Error()}
	}
	return b, true, nil
}
func (s *Files) Write(ctx context.Context, path, text string) error {
	_, e := s.c.Call(ctx, "fs::write", map[string]any{"path": path, "text": text})
	return e
}
func (s *Files) WriteBytes(ctx context.Context, path string, b []byte) error {
	_, e := s.c.Call(ctx, "fs::write", map[string]any{"path": path, "base64": base64.StdEncoding.EncodeToString(b)})
	return e
}
func (s *Files) List(ctx context.Context, path string) ([]FileEntry, error) {
	return callData[[]FileEntry](ctx, s.c, "fs::list", map[string]any{"path": path})
}
func (s *Files) Stat(ctx context.Context, path string) (*FileEntry, error) {
	r, e := s.c.Call(ctx, "fs::stat", map[string]any{"path": path})
	if e != nil {
		return nil, e
	}
	v := data(r)
	if len(v) == 0 || string(v) == "null" {
		return nil, nil
	}
	var x FileEntry
	if e = json.Unmarshal(v, &x); e != nil {
		return nil, e
	}
	x.Path = path
	if x.Name == "" {
		x.Name = FileChange{Path: path}.FileName()
	}
	return &x, nil
}
func (s *Files) Rename(ctx context.Context, from, to string) error {
	_, e := s.c.Call(ctx, "fs::rename", map[string]any{"from": from, "to": to})
	return e
}
func (s *Files) RenameOver(ctx context.Context, from, to string) error {
	_, e := s.c.Call(ctx, "fs::rename", map[string]any{"from": from, "to": to, "overwrite": true})
	return e
}
func (s *Files) Delete(ctx context.Context, path string) error {
	_, e := s.c.Call(ctx, "fs::delete", map[string]any{"path": path})
	return e
}

type StoredMedia struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	MIME string `json:"mime"`
	Size int64  `json:"size"`
}
type Media struct{ c *Client }

func (s *Media) Protect(ctx context.Context, key string) error {
	_, e := s.c.Call(ctx, "media::protect", map[string]any{"key": key})
	return e
}
func (s *Media) Release(ctx context.Context, key string) error {
	_, e := s.c.Call(ctx, "media::release", map[string]any{"key": key})
	return e
}
func (s *Media) Store(ctx context.Context, name string, b []byte) (StoredMedia, error) {
	return callData[StoredMedia](ctx, s.c, "media::store", map[string]any{"name": name, "base64": base64.StdEncoding.EncodeToString(b)})
}
func (s *Media) Read(ctx context.Context, key string) ([]byte, error) {
	r, e := s.c.Call(ctx, "media::read", map[string]any{"key": key})
	if e != nil {
		return nil, e
	}
	var x struct {
		Base64 string `json:"base64"`
	}
	_ = json.Unmarshal(data(r), &x)
	b, e := base64.StdEncoding.DecodeString(x.Base64)
	if e != nil {
		return nil, &Error{Kind: KindKernel, Message: "the kernel sent invalid base64: " + e.Error()}
	}
	return b, nil
}

type Bridge struct{ c *Client }

func (s *Bridge) Call(ctx context.Context, name, action string, params any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, "bridge::call", map[string]any{"bridge": name, "action": action, "params": params})
	if e != nil {
		return nil, e
	}
	v, e := requireData(r, "bridge answer")
	return v, e
}

type Plugins struct{ c *Client }

func (s *Plugins) Call(ctx context.Context, plugin, function string, input any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, "plugins::call", map[string]any{"plugin": plugin, "function": function, "input": input})
	if e != nil {
		if k, ok := e.(*Error); ok && (k.Kind == KindInvalidRequest || k.Kind == KindKernel) {
			return nil, MessageError(strings.TrimPrefix(k.Message, UserErrorPrefix))
		}
		return nil, e
	}
	return requireData(r, "plugin answer")
}
func (s *Plugins) Available(ctx context.Context, plugin string) (bool, error) {
	r, e := s.c.Call(ctx, "plugins::available", map[string]any{"plugin": plugin})
	if e != nil {
		return false, e
	}
	var available bool
	_ = json.Unmarshal(data(r), &available)
	return available, nil
}

type ActorKind string

const (
	ActorUser      ActorKind = "user"
	ActorVisitor   ActorKind = "visitor"
	ActorAnonymous ActorKind = "anonymous"
	ActorSystem    ActorKind = "system"
)

type Actor struct {
	Kind ActorKind `json:"kind"`
	ID   *string   `json:"id"`
}
type ContextInfo struct {
	Plugin       string   `json:"plugin"`
	Function     string   `json:"function"`
	Organization string   `json:"organization"`
	RequestID    string   `json:"request_id"`
	Actor        Actor    `json:"actor"`
	Now          string   `json:"now"`
	Roles        []string `json:"roles"`
}

func (v ContextInfo) Today() string {
	if len(v.Now) < 10 {
		return ""
	}
	return v.Now[:10]
}
func (v ContextInfo) HasRole(role string) bool {
	if v.Actor.Kind == ActorSystem {
		return true
	}
	for _, r := range v.Roles {
		if r == role || r == "org_admin" {
			return true
		}
	}
	return false
}
func (v ContextInfo) RequireRole(role string) error {
	if !v.HasRole(role) {
		return MessageError(fmt.Sprintf("you need the role `%s` to do this", role))
	}
	return nil
}
func (v ContextInfo) IsMember() bool { return v.Actor.Kind == ActorUser }

type CallContext struct{ c *Client }

func (s *CallContext) Current(ctx context.Context) (ContextInfo, error) {
	r, e := s.c.Call(ctx, "context::get", map[string]any{})
	if e != nil {
		return ContextInfo{}, e
	}
	return decode[ContextInfo](r)
}

type Events struct{ c *Client }
type ReceivedEvent struct {
	Event     string          `json:"event"`
	Source    string          `json:"source"`
	Payload   json.RawMessage `json:"payload"`
	EmittedBy *string         `json:"emitted_by"`
	Depth     uint32          `json:"depth"`
}

func (s *Events) Emit(ctx context.Context, event string, payload any) error {
	_, e := s.c.Call(ctx, "events::emit", map[string]any{"event": event, "payload": payload})
	return e
}
func (s *Events) Subscribe(ctx context.Context, event, function string) error {
	_, e := s.c.Call(ctx, "events::subscribe", map[string]any{"event": event, "function": function})
	return e
}
func (s *Events) Unsubscribe(ctx context.Context, event string) (bool, error) {
	r, e := s.c.Call(ctx, "events::unsubscribe", map[string]any{"event": event})
	if e != nil {
		return false, e
	}
	var x struct {
		Removed bool `json:"removed"`
	}
	_ = json.Unmarshal(data(r), &x)
	return x.Removed, nil
}

type Settings struct{ c *Client }

func (s *Settings) GetMany(ctx context.Context, keys []string) (map[string]json.RawMessage, error) {
	return callData[map[string]json.RawMessage](ctx, s.c, "settings::get", map[string]any{"keys": keys})
}
func (s *Settings) Get(ctx context.Context, key string) (json.RawMessage, bool, error) {
	m, e := s.GetMany(ctx, []string{key})
	if e != nil {
		return nil, false, e
	}
	v, ok := m[key]
	return v, ok, nil
}
func (s *Settings) GetText(ctx context.Context, key string) (string, bool, error) {
	v, ok, e := s.Get(ctx, key)
	if e != nil || !ok {
		return "", ok, e
	}
	var x string
	if json.Unmarshal(v, &x) != nil {
		return "", false, nil
	}
	x = strings.TrimSpace(x)
	return x, x != "", nil
}
func (s *Settings) Set(ctx context.Context, key string, value any) error {
	_, e := s.c.Call(ctx, "settings::set", map[string]any{"key": key, "value": value})
	return e
}

type I18n struct{ c *Client }

func (s *I18n) T(ctx context.Context, key string) (string, error) {
	return s.translate(ctx, map[string]any{"key": key})
}
func (s *I18n) TWith(ctx context.Context, key string, params any) (string, error) {
	return s.translate(ctx, map[string]any{"key": key, "params": params})
}
func (s *I18n) TIn(ctx context.Context, key, locale string, params any) (string, error) {
	return s.translate(ctx, map[string]any{"key": key, "locale": locale, "params": params})
}
func (s *I18n) translate(ctx context.Context, p any) (string, error) {
	r, e := s.c.Call(ctx, "i18n::t", p)
	if e != nil {
		return "", e
	}
	var text string
	if e = json.Unmarshal(data(r), &text); e != nil {
		return "", &Error{Kind: KindKernel, Message: "the kernel did not answer i18n::t with text"}
	}
	return text, nil
}

type History struct{ c *Client }

func (s *History) List(ctx context.Context, model, id string, before *uint64) ([]json.RawMessage, error) {
	p := map[string]any{"model": model, "id": id, "before_seq": before}
	return callData[[]json.RawMessage](ctx, s.c, "history::list", p)
}
func (s *History) Diff(ctx context.Context, model, id string, from uint64, to *uint64) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, "history::diff", map[string]any{"model": model, "id": id, "from": from, "to": to})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (s *History) Restore(ctx context.Context, model, id string, seq uint64) (json.RawMessage, error) {
	return s.raw(ctx, "history::restore", map[string]any{"model": model, "id": id, "seq": seq})
}
func (s *History) Undo(ctx context.Context, model, id string) (json.RawMessage, error) {
	return s.raw(ctx, "history::undo", map[string]any{"model": model, "id": id})
}
func (s *History) Redact(ctx context.Context, model, id string, fields []string, reason *string) (json.RawMessage, error) {
	return s.raw(ctx, "history::redact", map[string]any{"model": model, "id": id, "fields": fields, "reason": reason})
}
func (s *History) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return r, nil
}

type Import struct{ c *Client }

func (s *Import) Start(ctx context.Context, payload any) (json.RawMessage, error) {
	return s.raw(ctx, "import::start", payload)
}
func (s *Import) Status(ctx context.Context, job string) (json.RawMessage, error) {
	return s.raw(ctx, "import::status", map[string]any{"job": job})
}
func (s *Import) Result(ctx context.Context, job string, offset, limit uint32, onlyErrors bool) (json.RawMessage, error) {
	return s.raw(ctx, "import::result", map[string]any{"job": job, "offset": offset, "limit": limit, "only_errors": onlyErrors})
}
func (s *Import) Undo(ctx context.Context, job string) (json.RawMessage, error) {
	return s.raw(ctx, "import::undo", map[string]any{"job": job})
}
func (s *Import) Templates(ctx context.Context, model string) (json.RawMessage, error) {
	return s.raw(ctx, "import::templates", map[string]any{"model": model})
}
func (s *Import) Guess(ctx context.Context, model string, headers []string) (json.RawMessage, error) {
	return s.raw(ctx, "import::guess", map[string]any{"model": model, "headers": headers})
}
func (s *Import) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "import answer")
}

type Export struct{ c *Client }

func (s *Export) Run(ctx context.Context, payload any) (json.RawMessage, error) {
	return s.raw(ctx, "export::run", payload)
}
func (s *Export) Status(ctx context.Context, job string) (json.RawMessage, error) {
	return s.raw(ctx, "export::status", map[string]any{"job": job})
}
func (s *Export) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "export answer")
}

type Report struct{ c *Client }

func (s *Report) Query(ctx context.Context, payload any) (json.RawMessage, error) {
	return s.raw(ctx, "report::query", payload)
}
func (s *Report) Sources(ctx context.Context, payload any) (json.RawMessage, error) {
	return s.raw(ctx, "report::sources", payload)
}
func (s *Report) Export(ctx context.Context, payload any) (json.RawMessage, error) {
	return s.raw(ctx, "report::export", payload)
}
func (s *Report) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "report answer")
}

type AI struct{ c *Client }

func (s *AI) Complete(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::complete", p)
}
func (s *AI) Submit(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::submit", p)
}
func (s *AI) Result(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::result", p)
}
func (s *AI) Embed(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::embed", p)
}
func (s *AI) Index(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::index", p)
}
func (s *AI) Search(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::search", p)
}
func (s *AI) Forget(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ai::forget", p)
}
func (s *AI) Status(ctx context.Context) (json.RawMessage, error) {
	return s.raw(ctx, "ai::status", map[string]any{})
}
func (s *AI) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "AI answer")
}

type OCR struct{ c *Client }

func (s *OCR) Parse(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ocr::parse", p)
}
func (s *OCR) Submit(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ocr::submit", p)
}
func (s *OCR) Result(ctx context.Context, p any) (json.RawMessage, error) {
	return s.raw(ctx, "ocr::result", p)
}
func (s *OCR) Status(ctx context.Context) (json.RawMessage, error) {
	return s.raw(ctx, "ocr::status", map[string]any{})
}
func (s *OCR) raw(ctx context.Context, cmd string, p any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, cmd, p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "OCR answer")
}

type Mail struct{ c *Client }

func (s *Mail) Thread(ctx context.Context, payload any) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, "mail::thread", payload)
	if e != nil {
		return nil, e
	}
	return requireData(r, "mail thread")
}

type Records struct{ c *Client }

func (s *Records) Require(ctx context.Context, model, id, what string) (json.RawMessage, error) {
	v, e := s.c.DB.Get(ctx, model, id)
	if e != nil {
		return nil, e
	}
	if len(v) == 0 || string(v) == "null" {
		return nil, MessageError(fmt.Sprintf("there is no %s `%s`", what, id))
	}
	return v, nil
}
func (s *Records) NextNumber(ctx context.Context, series, prefix string, width int) (string, error) {
	found, e := s.c.DB.Find("counter").Filter("key", series).First(ctx)
	if e != nil {
		return "", e
	}
	var row json.RawMessage
	if found != nil {
		row = *found
	}
	var rec map[string]json.RawMessage
	if len(row) == 0 {
		row, e = s.c.DB.Create(ctx, "counter", map[string]any{"key": series, "next": 0})
		if e != nil {
			found, e = s.c.DB.Find("counter").Filter("key", series).First(ctx)
			if found != nil {
				row = *found
			}
		}
		if e != nil {
			return "", e
		}
		if len(row) == 0 {
			return "", MessageError("could not start the number series")
		}
	}
	_ = json.Unmarshal(row, &rec)
	var id string
	_ = json.Unmarshal(rec["id"], &id)
	updated, e := s.c.DB.Increment(ctx, "counter", id, "next", 1)
	if e != nil {
		return "", e
	}
	if len(updated) == 0 || string(updated) == "null" {
		return "", MessageError("could not count")
	}
	_ = json.Unmarshal(updated, &rec)
	var n int64
	_ = json.Unmarshal(rec["next"], &n)
	return fmt.Sprintf("%s%0*d", prefix, width, n), nil
}

// Text is a text field of a record; empty text counts as no value.
func (s *Records) Text(record map[string]any, field string) (string, bool) {
	v, ok := record[field].(string)
	return v, ok && v != ""
}

// IDOf is the record's id.
func (s *Records) IDOf(record map[string]any) (string, error) {
	if id, ok := s.Text(record, "id"); ok {
		return id, nil
	}
	return "", MessageError("the record has no id")
}

// Pick keeps only the fields of input named in names: what a caller is allowed to set.
func (s *Records) Pick(input map[string]any, names ...string) map[string]any {
	out := map[string]any{}
	for _, n := range names {
		if v, ok := input[n]; ok {
			out[n] = v
		}
	}
	return out
}

// IsOff reports whether a boolean field is explicitly false (an absent field is not).
func (s *Records) IsOff(record map[string]any, field string) bool {
	v, ok := record[field].(bool)
	return ok && !v
}

// Today is today's date in UTC as YYYY-MM-DD.
func (s *Records) Today(ctx context.Context) (string, error) {
	info, err := s.c.Context.Current(ctx)
	if err != nil {
		return "", err
	}
	if t := info.Today(); t != "" {
		return t, nil
	}
	return "", MessageError("the kernel did not say what day it is")
}
