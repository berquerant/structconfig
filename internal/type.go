package internal

import "reflect"

// Type is the metadata of struct.
type Type struct {
	typ    reflect.Type // Struct
	prefix string
}

// NewType constructs [Type] from struct value.
// prefix is for [Tag].
func NewType(v any, prefix string) (*Type, error) {
	t := reflect.TypeOf(v)
	if t == nil {
		return nil, JoinErrors(ErrNotStruct, Errorf("cannot accept nil"))
	}
	if x := t.Kind(); x != reflect.Struct {
		return nil, JoinErrors(ErrNotStruct, Errorf("cannot accept type %s", t.Name()))
	}
	return &Type{
		typ:    t,
		prefix: prefix,
	}, nil
}

// Fields returns the metadata of all exported fields of the struct.
func (t Type) Fields() []StructField {
	xs := make([]StructField, 0, t.typ.NumField())
	for x := range t.typ.Fields() {
		if !x.IsExported() {
			continue
		}
		xs = append(xs, NewStructField(
			x.Name,
			x.Type.Kind(),
			NewTag(x.Tag, t.prefix),
			x.Type,
		))
	}
	return xs
}

// Name returns the name of the struct.
func (t Type) Name() string {
	return t.typ.Name()
}

// Accept [Call] r on each of [Type.Fields].
func (t Type) Accept(r Receptor) error {
	for _, f := range t.Fields() {
		if err := Call(r, f); err != nil {
			return err
		}
	}
	return nil
}
