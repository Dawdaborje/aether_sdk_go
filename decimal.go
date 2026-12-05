package aethersdk

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

const MaxDecimalScale = 9

var minI64 = new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 63))
var maxI64 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(1))

type Decimal struct {
	units *big.Int
	scale uint32
}

func (d Decimal) unitsValue() *big.Int {
	if d.units == nil {
		return new(big.Int)
	}
	return new(big.Int).Set(d.units)
}

func DecimalFromUnits(units int64, scale uint32) (Decimal, error) {
	if scale > MaxDecimalScale {
		return Decimal{}, MessageError("at most 9 digits after the point")
	}
	return Decimal{big.NewInt(units), scale}, nil
}
func DecimalZero(scale uint32) Decimal {
	if scale > MaxDecimalScale {
		scale = MaxDecimalScale
	}
	return Decimal{big.NewInt(0), scale}
}
func DecimalWhole(value int64, scale uint32) (Decimal, error) {
	if scale > MaxDecimalScale {
		scale = MaxDecimalScale
	}
	return checkedDecimal(new(big.Int).Mul(big.NewInt(value), pow10(scale)), scale)
}
func ParseDecimal(text string) (Decimal, error) {
	t := strings.TrimSpace(text)
	negative := false
	if strings.HasPrefix(t, "-") {
		negative = true
		t = t[1:]
	} else if strings.HasPrefix(t, "+") {
		t = t[1:]
	}
	parts := strings.Split(t, ".")
	if len(parts) > 2 {
		return Decimal{}, decimalBad(text)
	}
	whole, fraction := "", ""
	whole = parts[0]
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if whole == "" && fraction == "" || len(fraction) > MaxDecimalScale {
		return Decimal{}, decimalBad(text)
	}
	for _, r := range whole + fraction {
		if r < '0' || r > '9' {
			return Decimal{}, decimalBad(text)
		}
	}
	digits := strings.TrimLeft(whole, "0") + fraction
	if digits == "" {
		digits = "0"
	}
	if len(digits) > 17 {
		return Decimal{}, MessageError("the number is too large")
	}
	n, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Decimal{}, decimalBad(text)
	}
	if negative {
		n.Neg(n)
	}
	return Decimal{n, uint32(len(fraction))}, nil
}
func decimalBad(s string) error {
	return MessageError(fmt.Sprintf("`%s` is not a decimal number like 12.34", s))
}
func checkedDecimal(units *big.Int, scale uint32) (Decimal, error) {
	if units.Cmp(minI64) < 0 || units.Cmp(maxI64) > 0 {
		return Decimal{}, MessageError("the number is too large")
	}
	return Decimal{new(big.Int).Set(units), scale}, nil
}
func pow10(n uint32) *big.Int      { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }
func (d Decimal) Scale() uint32    { return d.scale }
func (d Decimal) Units() int64     { return d.unitsValue().Int64() }
func (d Decimal) IsZero() bool     { return d.unitsValue().Sign() == 0 }
func (d Decimal) IsNegative() bool { return d.unitsValue().Sign() < 0 }
func (d Decimal) WithScale(scale uint32) (Decimal, error) {
	if scale > MaxDecimalScale {
		return Decimal{}, MessageError("at most 9 digits after the point")
	}
	n := d.unitsValue()
	if scale > d.scale {
		n.Mul(n, pow10(scale-d.scale))
	} else if scale < d.scale {
		div := pow10(d.scale - scale)
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(n, div, r)
		if r.Sign() != 0 {
			return Decimal{}, MessageError("the number has more digits after the point than allowed")
		}
		n = q
	}
	return checkedDecimal(n, scale)
}
func (d Decimal) CheckedAdd(other Decimal) (Decimal, error) {
	a, b, s, e := d.align(other)
	if e != nil {
		return Decimal{}, e
	}
	return checkedDecimal(new(big.Int).Add(a, b), s)
}
func (d Decimal) CheckedSub(other Decimal) (Decimal, error) {
	a, b, s, e := d.align(other)
	if e != nil {
		return Decimal{}, e
	}
	return checkedDecimal(new(big.Int).Sub(a, b), s)
}
func (d Decimal) Add(other Decimal) Decimal {
	v, e := d.CheckedAdd(other)
	if e != nil {
		return d
	}
	return v
}
func (d Decimal) Sub(other Decimal) Decimal {
	v, e := d.CheckedSub(other)
	if e != nil {
		return d
	}
	return v
}
func (d Decimal) Neg() Decimal { return Decimal{new(big.Int).Neg(d.unitsValue()), d.scale} }
func (d Decimal) Compare(other Decimal) int {
	a, b, _, e := d.align(other)
	if e != nil {
		return 0
	}
	return a.Cmp(b)
}
func (d Decimal) align(other Decimal) (*big.Int, *big.Int, uint32, error) {
	s := d.scale
	if other.scale > s {
		s = other.scale
	}
	a, e := d.WithScale(s)
	if e != nil {
		return nil, nil, 0, e
	}
	b, e := other.WithScale(s)
	if e != nil {
		return nil, nil, 0, e
	}
	return a.units, b.units, s, nil
}
func (d Decimal) RoundTo(scale uint32) Decimal {
	if scale > MaxDecimalScale {
		scale = MaxDecimalScale
	}
	if scale >= d.scale {
		v, e := d.WithScale(scale)
		if e != nil {
			return d
		}
		return v
	}
	div := pow10(d.scale - scale)
	half := new(big.Int).Quo(div, big.NewInt(2))
	n := d.unitsValue()
	if n.Sign() < 0 {
		n.Sub(n, half)
	} else {
		n.Add(n, half)
	}
	n.Quo(n, div)
	v, e := checkedDecimal(n, scale)
	if e != nil {
		return d
	}
	return v
}
func (d Decimal) TimesRatio(numerator, denominator int64) (Decimal, error) {
	if denominator == 0 {
		return Decimal{}, MessageError("cannot divide by zero")
	}
	n := new(big.Int).Mul(d.unitsValue(), big.NewInt(numerator))
	return checkedDecimal(roundQuotient(n, big.NewInt(denominator)), d.scale)
}
func (d Decimal) Times(other Decimal, scale uint32) (Decimal, error) {
	if scale > MaxDecimalScale {
		scale = MaxDecimalScale
	}
	n := new(big.Int).Mul(d.unitsValue(), other.unitsValue())
	digits := d.scale + other.scale
	if digits > scale {
		n = roundQuotient(n, pow10(digits-scale))
	} else {
		n.Mul(n, pow10(scale-digits))
	}
	return checkedDecimal(n, scale)
}
func (d Decimal) Div(other Decimal, scale uint32) (Decimal, error) {
	if other.IsZero() {
		return Decimal{}, MessageError("cannot divide by zero")
	}
	if scale > MaxDecimalScale {
		scale = MaxDecimalScale
	}
	n := new(big.Int).Mul(d.unitsValue(), pow10(other.scale+scale))
	den := new(big.Int).Mul(other.unitsValue(), pow10(d.scale))
	return checkedDecimal(roundQuotient(n, den), scale)
}
func (d Decimal) RoundToHalf() (Decimal, error) {
	twice, e := d.TimesRatio(2, 1)
	if e != nil {
		return Decimal{}, e
	}
	rounded := twice.RoundTo(0)
	aligned, e := rounded.WithScale(d.scale)
	if e != nil {
		return Decimal{}, e
	}
	return aligned.TimesRatio(1, 2)
}
func roundQuotient(n, d *big.Int) *big.Int {
	abs := new(big.Int).Abs(new(big.Int).Set(d))
	half := new(big.Int).Quo(abs, big.NewInt(2))
	x := new(big.Int).Set(n)
	if (n.Sign() >= 0) == (d.Sign() > 0) {
		x.Add(x, half)
	} else {
		x.Sub(x, half)
	}
	return x.Quo(x, d)
}
func (d Decimal) String() string {
	n := d.unitsValue()
	sign := ""
	if n.Sign() < 0 {
		sign = "-"
		n.Abs(n)
	}
	digits := n.String()
	if d.scale == 0 {
		return sign + digits
	}
	for len(digits) <= int(d.scale) {
		digits = "0" + digits
	}
	i := len(digits) - int(d.scale)
	return sign + digits[:i] + "." + digits[i:]
}
func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(fmt.Sprintf("%q", d.String())), nil }
func (d *Decimal) UnmarshalJSON(b []byte) error {
	var s string
	if len(b) > 0 && b[0] == '"' {
		if e := json.Unmarshal(b, &s); e != nil {
			return e
		}
	} else {
		s = string(b)
	}
	v, e := ParseDecimal(s)
	if e == nil {
		*d = v
	}
	return e
}
