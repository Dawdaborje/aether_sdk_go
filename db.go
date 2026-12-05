package aethersdk

import (
	"context"
	"encoding/json"
	"strings"
)

type Database struct{ c *Client }
type Model[T any] struct {
	db   *Database
	Name string
}

// ModelOf creates a typed handle for one model granted to the plugin.
func ModelOf[T any](db *Database, name string) *Model[T] { return &Model[T]{db: db, Name: name} }
func (m *Model[T]) Get(ctx context.Context, id string) (*T, error) {
	return GetAs[T](m.db, ctx, m.Name, id)
}
func (m *Model[T]) Find() *Find[T] { return FindAs[T](m.db, m.Name) }
func (m *Model[T]) Create(ctx context.Context, value T) (T, error) {
	return CreateAs[T](m.db, ctx, m.Name, value)
}
func (m *Model[T]) Update(ctx context.Context, id string, changes any) (*T, error) {
	return UpdateAs[T](m.db, ctx, m.Name, id, changes)
}
func (m *Model[T]) Delete(ctx context.Context, id string) (*T, error) {
	return DeleteAs[T](m.db, ctx, m.Name, id)
}
func (m *Model[T]) Increment(ctx context.Context, id, field string, by float64) (*T, error) {
	return IncrementAs[T](m.db, ctx, m.Name, id, field, by)
}

func (d *Database) Get(ctx context.Context, model, id string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::get", map[string]any{"model": model, "id": id})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (d *Database) GetOmitting(ctx context.Context, model, id string, omit []string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::get", map[string]any{"model": model, "id": id, "omit": omit})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (d *Database) GetExpanded(ctx context.Context, model, id string, expand []string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::get", map[string]any{"model": model, "id": id, "expand": expand})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (d *Database) GetAsOf(ctx context.Context, model, id string, at any) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::get", map[string]any{"model": model, "id": id, "as_of": at})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func GetAs[T any](d *Database, ctx context.Context, model, id string) (*T, error) {
	v, e := d.Get(ctx, model, id)
	if e != nil || len(v) == 0 || string(v) == "null" {
		return nil, e
	}
	x, e := decode[T](v)
	return &x, e
}
func (d *Database) Transitions(ctx context.Context, model, id string) ([]Transition, error) {
	return callData[[]Transition](ctx, d.c, "db::transitions", map[string]any{"model": model, "id": id})
}

type Transition struct {
	Name  string   `json:"name"`
	Label string   `json:"label"`
	From  []string `json:"from"`
	To    string   `json:"to"`
}

func (d *Database) Find(model string) *Find[json.RawMessage] {
	return FindAs[json.RawMessage](d, model)
}

// FindAs creates a typed query builder. Go does not support generic methods,
// so typed queries are created with this package function.
func FindAs[T any](d *Database, model string) *Find[T] {
	return &Find[T]{db: d, model: model, filter: map[string]any{}}
}
func (d *Database) Create(ctx context.Context, model string, value any) (json.RawMessage, error) {
	v, e := recordObject(value)
	if e != nil {
		return nil, e
	}
	r, e := d.c.Call(ctx, "db::create", map[string]any{"model": model, "data": v})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func CreateAs[T any](d *Database, ctx context.Context, model string, value any) (T, error) {
	var zero T
	v, e := d.Create(ctx, model, value)
	if e != nil {
		return zero, e
	}
	return decode[T](v)
}
func (d *Database) Update(ctx context.Context, model, id string, changes any) (json.RawMessage, error) {
	v, e := recordObject(changes)
	if e != nil {
		return nil, e
	}
	r, e := d.c.Call(ctx, "db::update", map[string]any{"model": model, "id": id, "data": v})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func UpdateAs[T any](d *Database, ctx context.Context, model, id string, changes any) (*T, error) {
	v, e := d.Update(ctx, model, id, changes)
	if e != nil || len(v) == 0 || string(v) == "null" {
		return nil, e
	}
	x, e := decode[T](v)
	return &x, e
}
func (d *Database) Delete(ctx context.Context, model, id string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::delete", map[string]any{"model": model, "id": id})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func DeleteAs[T any](d *Database, ctx context.Context, model, id string) (*T, error) {
	v, e := d.Delete(ctx, model, id)
	if e != nil || len(v) == 0 || string(v) == "null" {
		return nil, e
	}
	x, e := decode[T](v)
	return &x, e
}
func (d *Database) Increment(ctx context.Context, model, id, field string, by any) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::increment", map[string]any{"model": model, "id": id, "field": field, "by": by})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func IncrementAs[T any](d *Database, ctx context.Context, model, id, field string, by float64) (*T, error) {
	v, e := d.Increment(ctx, model, id, field, by)
	if e != nil || len(v) == 0 || string(v) == "null" {
		return nil, e
	}
	x, e := decode[T](v)
	return &x, e
}
func (d *Database) IncrementDecimal(ctx context.Context, model, id, field, by string) (json.RawMessage, error) {
	return d.Increment(ctx, model, id, field, by)
}
func (d *Database) Upsert(ctx context.Context, model string, key, value any) (json.RawMessage, bool, error) {
	r, e := d.c.Call(ctx, "db::upsert", map[string]any{"model": model, "key": key, "data": value})
	if e != nil {
		return nil, false, e
	}
	var x struct {
		Created bool `json:"created"`
	}
	_ = json.Unmarshal(r, &x)
	v := data(r)
	if len(v) == 0 || string(v) == "null" {
		return nil, false, MessageError("the record is gone")
	}
	return v, x.Created, nil
}
func (d *Database) Relate(ctx context.Context, model, field, id string, to []string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::relate", map[string]any{"model": model, "field": field, "id": id, "to": to})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (d *Database) Unrelate(ctx context.Context, model, field, id string, to []string) (json.RawMessage, error) {
	r, e := d.c.Call(ctx, "db::unrelate", map[string]any{"model": model, "field": field, "id": id, "to": to})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (d *Database) Related(ctx context.Context, model, field, id string, reverse bool) ([]json.RawMessage, error) {
	p := map[string]any{"model": model, "field": field, "id": id}
	if reverse {
		p["reverse"] = true
	}
	return callData[[]json.RawMessage](ctx, d.c, "db::related", p)
}
func (d *Database) Count(ctx context.Context, model string, filter Filter) (uint64, error) {
	var n uint64
	r, e := d.c.Call(ctx, "db::count", map[string]any{"model": model, "filter": filter.value()})
	if e != nil {
		return 0, e
	}
	if e = json.Unmarshal(data(r), &n); e != nil {
		return 0, &Error{Kind: KindKernel, Message: "the kernel did not return a count"}
	}
	return n, nil
}
func (d *Database) Search(ctx context.Context, model string, q *string, fields []string, filter Filter, order *string, limit, offset *uint32) (json.RawMessage, error) {
	p := map[string]any{"model": model, "filter": filter.value(), "fields": fields}
	if q != nil && strings.TrimSpace(*q) != "" {
		p["q"] = strings.TrimSpace(*q)
	}
	if order != nil && strings.TrimSpace(*order) != "" {
		p["order"] = strings.TrimSpace(*order)
	}
	if limit != nil {
		p["limit"] = *limit
	}
	if offset != nil {
		p["offset"] = *offset
	}
	r, e := d.c.Call(ctx, "db::search", p)
	if e != nil {
		return nil, e
	}
	return requireData(r, "search results")
}

type Figure any

func CountFigure() Figure         { return "count" }
func Sum(field string) Figure     { return map[string]string{"sum": field} }
func Average(field string) Figure { return map[string]string{"avg": field} }
func Minimum(field string) Figure { return map[string]string{"min": field} }
func Maximum(field string) Figure { return map[string]string{"max": field} }
func (d *Database) Aggregate(ctx context.Context, model string, filter Filter, groupBy []string, figures map[string]Figure) ([]json.RawMessage, error) {
	return callData[[]json.RawMessage](ctx, d.c, "db::aggregate", map[string]any{"model": model, "filter": filter.value(), "group_by": groupBy, "aggs": figures})
}
func recordObject(value any) (map[string]any, error) {
	b, e := json.Marshal(value)
	if e != nil {
		return nil, &Error{Kind: KindJSON, Message: e.Error()}
	}
	var fields map[string]any
	if e = json.Unmarshal(b, &fields); e != nil || fields == nil {
		return nil, &Error{Kind: KindInvalidRequest, Message: "a record must serialize to a JSON object"}
	}
	if id, ok := fields["id"]; ok && id == nil {
		delete(fields, "id")
	}
	return fields, nil
}

type Filter struct{ Expr map[string]any }

func AllFilter() Filter                          { return Filter{Expr: map[string]any{}} }
func FilterFromJSON(value map[string]any) Filter { return Filter{Expr: value} }
func filterOp(field, op string, value any) Filter {
	return Filter{Expr: map[string]any{field: map[string]any{op: value}}}
}
func Equal(field string, v any) Filter         { return filterOp(field, "eq", v) }
func NotEqual(field string, v any) Filter      { return filterOp(field, "ne", v) }
func GreaterThan(field string, v any) Filter   { return filterOp(field, "gt", v) }
func AtLeast(field string, v any) Filter       { return filterOp(field, "gte", v) }
func LessThan(field string, v any) Filter      { return filterOp(field, "lt", v) }
func AtMost(field string, v any) Filter        { return filterOp(field, "lte", v) }
func OneOf(field string, values []any) Filter  { return filterOp(field, "in", values) }
func NoneOf(field string, values []any) Filter { return filterOp(field, "nin", values) }
func Like(field, text string) Filter           { return filterOp(field, "like", text) }
func IsEmpty(field string) Filter              { return filterOp(field, "null", true) }
func IsSet(field string) Filter                { return filterOp(field, "null", false) }
func (f Filter) value() map[string]any {
	if f.Expr == nil {
		return map[string]any{}
	}
	return f.Expr
}

// MatchesAll reports whether the filter has no clauses.
func (f Filter) MatchesAll() bool        { return len(f.Expr) == 0 }
func (f Filter) And(other Filter) Filter { return joinFilter("and", f, other) }
func (f Filter) Or(other Filter) Filter  { return joinFilter("or", f, other) }
func Not(f Filter) Filter                { return Filter{Expr: map[string]any{"not": f.value()}} }
func Any(filters ...Filter) Filter {
	if len(filters) == 0 {
		return Filter{Expr: map[string]any{"or": []any{}}}
	}
	return joinFilter("or", filters...)
}
func Every(filters ...Filter) Filter {
	if len(filters) == 0 {
		return Filter{Expr: map[string]any{"and": []any{}}}
	}
	return joinFilter("and", filters...)
}
func joinFilter(op string, filters ...Filter) Filter {
	xs := make([]any, 0, len(filters))
	for _, f := range filters {
		xs = append(xs, f.value())
	}
	return Filter{Expr: map[string]any{op: xs}}
}

type Find[T any] struct {
	db            *Database
	model         string
	filter        map[string]any
	limit, offset *uint32
	order         *string
	expand, omit  []string
	asOf          *string
}

func (f *Find[T]) Filter(field string, value any) *Find[T] {
	if f.filter == nil {
		f.filter = map[string]any{}
	}
	f.filter[field] = value
	return f
}
func (f *Find[T]) Matching(v Filter) *Find[T] {
	if len(f.filter) == 0 {
		f.filter = v.value()
	} else {
		f.filter = map[string]any{"and": []any{f.filter, v.value()}}
	}
	return f
}
func (f *Find[T]) OrderBy(v string) *Find[T] { f.order = &v; return f }
func (f *Find[T]) Expand(v string) *Find[T]  { f.expand = append(f.expand, v); return f }
func (f *Find[T]) Omit(v ...string) *Find[T] { f.omit = append(f.omit, v...); return f }
func (f *Find[T]) Limit(v uint32) *Find[T]   { f.limit = &v; return f }
func (f *Find[T]) Offset(v uint32) *Find[T]  { f.offset = &v; return f }
func (f *Find[T]) AsOf(v string) *Find[T]    { f.asOf = &v; return f }
func (f *Find[T]) request(forceLimit *uint32) map[string]any {
	p := map[string]any{"model": f.model, "filter": f.filter}
	if f.filter == nil {
		p["filter"] = map[string]any{}
	}
	if forceLimit != nil {
		p["limit"] = *forceLimit
	} else if f.limit != nil {
		p["limit"] = *f.limit
	}
	if f.offset != nil {
		p["offset"] = *f.offset
	}
	if f.order != nil {
		p["order"] = *f.order
	}
	if len(f.expand) > 0 {
		p["expand"] = f.expand
	}
	if len(f.omit) > 0 {
		p["omit"] = f.omit
	}
	if f.asOf != nil {
		p["as_of"] = *f.asOf
	}
	return p
}
func (f *Find[T]) All(ctx context.Context) ([]T, error) {
	return callData[[]T](ctx, f.db.c, "db::find", f.request(nil))
}
func (f *Find[T]) First(ctx context.Context) (*T, error) {
	n := uint32(1)
	rows, e := callData[[]T](ctx, f.db.c, "db::find", f.request(&n))
	if e != nil || len(rows) == 0 {
		return nil, e
	}
	return &rows[0], nil
}
func (f *Find[T]) Count(ctx context.Context) (uint64, error) {
	if f.asOf != nil {
		return 0, &Error{Kind: KindKernel, Message: "the past cannot be counted; use AsOf(..).All()"}
	}
	return f.db.Count(ctx, f.model, Filter{Expr: f.filter})
}
func (f *Find[T]) Aggregate(ctx context.Context, groupBy []string, figures map[string]Figure) ([]json.RawMessage, error) {
	if f.asOf != nil {
		return nil, &Error{Kind: KindKernel, Message: "the past cannot be grouped; use AsOf(..).All()"}
	}
	return f.db.Aggregate(ctx, f.model, Filter{Expr: f.filter}, groupBy, figures)
}

type WalkDirection string

const (
	WalkDown WalkDirection = "down"
	WalkUp   WalkDirection = "up"
)

type Tree struct {
	db               *Database
	model, field, id string
	direction        WalkDirection
	depth            *uint32
	includeSelf      bool
}

func (d *Database) Tree(model, field, id string) *Tree {
	return &Tree{db: d, model: model, field: field, id: id, direction: WalkDown}
}
func (t *Tree) Walk(v WalkDirection) *Tree { t.direction = v; return t }
func (t *Tree) Depth(v uint32) *Tree       { t.depth = &v; return t }
func (t *Tree) IncludeSelf() *Tree         { t.includeSelf = true; return t }
func (t *Tree) All(ctx context.Context) ([]json.RawMessage, error) {
	p := map[string]any{"model": t.model, "field": t.field, "id": t.id, "direction": t.direction, "include_self": t.includeSelf}
	if t.depth != nil {
		p["depth"] = *t.depth
	}
	return callData[[]json.RawMessage](ctx, t.db.c, "db::tree", p)
}

type Transaction struct {
	db  *Database
	ops []map[string]any
}

func (d *Database) Transaction() *Transaction { return &Transaction{db: d} }
func (t *Transaction) Create(model string, data any) *Transaction {
	v, e := recordObject(data)
	if e != nil {
		t.ops = append(t.ops, map[string]any{"op": "create", "model": model, "data": nil})
		return t
	}
	t.ops = append(t.ops, map[string]any{"op": "create", "model": model, "data": v})
	return t
}
func (t *Transaction) Update(model, id string, changes any) *Transaction {
	v, e := recordObject(changes)
	if e != nil {
		v = nil
	}
	t.ops = append(t.ops, map[string]any{"op": "update", "model": model, "id": id, "data": v})
	return t
}
func (t *Transaction) Delete(model, id string) *Transaction {
	t.ops = append(t.ops, map[string]any{"op": "delete", "model": model, "id": id})
	return t
}
func (t *Transaction) Increment(model, id, field string, by any) *Transaction {
	t.ops = append(t.ops, map[string]any{"op": "increment", "model": model, "id": id, "field": field, "by": by})
	return t
}
func (t *Transaction) Ops() []map[string]any { return append([]map[string]any(nil), t.ops...) }
func (t *Transaction) Run(ctx context.Context) ([]json.RawMessage, error) {
	if e := t.validate(); e != nil {
		return nil, e
	}
	return callData[[]json.RawMessage](ctx, t.db.c, "db::transaction", map[string]any{"ops": t.ops})
}
func (t *Transaction) RunQuiet(ctx context.Context) error {
	if e := t.validate(); e != nil {
		return e
	}
	_, e := t.db.c.Call(ctx, "db::transaction", map[string]any{"ops": t.ops, "quiet": true})
	return e
}
func (t *Transaction) validate() error {
	if len(t.ops) > 500 {
		return &Error{Kind: KindInvalidRequest, Message: "a transaction may contain at most 500 writes"}
	}
	for _, op := range t.ops {
		if op["data"] == nil && op["op"] != "delete" && op["op"] != "increment" {
			return &Error{Kind: KindInvalidRequest, Message: "a record must serialize to a JSON object"}
		}
	}
	return nil
}
