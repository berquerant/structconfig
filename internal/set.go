package internal

import (
	"reflect"
	"time"
)

// SetReceptor returns a new PairsReceptor to set value to ptr.
//
// ptr should be a pointer of struct.
// get returns the raw string value to parse, or [ErrSkipParse] to skip the field
// or [ErrParseAsDefault] to set the zero value.
// converter converts the result of get().
//
// You can customize how unsupported field values are set by anyCallback,
// if nil, disable this feature.
// Example of anyCallback:
//
//	func(field StructField, str string, fieldPtr func() reflect.Value) error {
//	  var xs []int
//	  if err := json.Unmarshal([]byte(str), &xs); err != nil {
//	    return err
//	  }
//	  fieldPtr().Set(reflect.ValueOf(xs))
//	  return nil
//	}
//
// anyCallback should parse str and set the value to fieldPtr.
func SetReceptor(
	ptr any,
	get func(StructField) (string, error),
	converter Converter,
	anyCallback func(StructField, string, func() reflect.Value) error,
	onSet func(StructField, any),
) (*PairsReceptor, error) {
	typedReceptor, err := SetTypedReceptor(ptr, anyCallback, onSet)
	if err != nil {
		return nil, err
	}
	r := PairsSynthReceptor(get, converter, typedReceptor)
	r.StringSlicePair = NewParsePair(
		func(s StructField) ([]string, error) {
			x, err := get(s)
			if err != nil {
				return nil, err
			}
			return ParseStringSlice(x, s.Tag().Split(), s.Tag().Sep())
		},
		typedReceptor.StringSlice,
	)
	return r, nil
}

func SetTypedReceptor(
	ptr any,
	anyCallback func(StructField, string, func() reflect.Value) error,
	onSet func(StructField, any),
) (*DefaultTypedReceptor, error) {
	typ := reflect.TypeOf(ptr)
	if typ == nil || typ.Kind() != reflect.Pointer || typ.Elem().Kind() != reflect.Struct {
		return nil, JoinErrors(ErrNotStructPointer)
	}

	v := reflect.ValueOf(ptr)
	if v.IsNil() {
		return nil, JoinErrors(ErrNotStructPointer)
	}
	fv := func(s StructField) reflect.Value {
		return v.Elem().FieldByName(s.Name())
	}
	notify := func(s StructField, val any) {
		if onSet != nil {
			onSet(s, val)
		}
	}

	setInt := func(s StructField, v int64, rawVal any) error {
		fv(s).SetInt(v)
		notify(s, rawVal)
		return nil
	}
	setUint := func(s StructField, v uint64, rawVal any) error {
		fv(s).SetUint(v)
		notify(s, rawVal)
		return nil
	}
	setFloat := func(s StructField, v float64, rawVal any) error {
		fv(s).SetFloat(v)
		notify(s, rawVal)
		return nil
	}
	setVal := func(s StructField, val reflect.Value, rawVal any) error {
		fv(s).Set(val)
		notify(s, rawVal)
		return nil
	}
	setAnyVal := func(s StructField, v any) error {
		return setVal(s, reflect.ValueOf(v), v)
	}

	return &DefaultTypedReceptor{
		BoolFunc: func(s StructField, v bool) error {
			fv(s).SetBool(v)
			notify(s, v)
			return nil
		},
		IntFunc:          func(s StructField, v int) error { return setInt(s, int64(v), v) },
		Int8Func:         func(s StructField, v int8) error { return setInt(s, int64(v), v) },
		Int16Func:        func(s StructField, v int16) error { return setInt(s, int64(v), v) },
		Int32Func:        func(s StructField, v int32) error { return setInt(s, int64(v), v) },
		Int64Func:        func(s StructField, v int64) error { return setInt(s, v, v) },
		UintFunc:         func(s StructField, v uint) error { return setUint(s, uint64(v), v) },
		Uint8Func:        func(s StructField, v uint8) error { return setUint(s, uint64(v), v) },
		Uint16Func:       func(s StructField, v uint16) error { return setUint(s, uint64(v), v) },
		Uint32Func:       func(s StructField, v uint32) error { return setUint(s, uint64(v), v) },
		Uint64Func:       func(s StructField, v uint64) error { return setUint(s, v, v) },
		Float32Func:      func(s StructField, v float32) error { return setFloat(s, float64(v), v) },
		Float64Func:      func(s StructField, v float64) error { return setFloat(s, v, v) },
		StringFunc:       func(s StructField, v string) error { fv(s).SetString(v); notify(s, v); return nil },
		BoolSliceFunc:    func(s StructField, v []bool) error { return setAnyVal(s, v) },
		IntSliceFunc:     func(s StructField, v []int) error { return setAnyVal(s, v) },
		Int32SliceFunc:   func(s StructField, v []int32) error { return setAnyVal(s, v) },
		Int64SliceFunc:   func(s StructField, v []int64) error { return setAnyVal(s, v) },
		UintSliceFunc:    func(s StructField, v []uint) error { return setAnyVal(s, v) },
		Float32SliceFunc: func(s StructField, v []float32) error { return setAnyVal(s, v) },
		Float64SliceFunc: func(s StructField, v []float64) error { return setAnyVal(s, v) },
		StringSliceFunc:  func(s StructField, v []string) error { return setAnyVal(s, v) },
		DurationFunc:     func(s StructField, v time.Duration) error { return setInt(s, int64(v), v) },
		TimeFunc:         func(s StructField, v time.Time) error { return setAnyVal(s, v) },
		CountFunc: func(s StructField, v int) error {
			f := fv(s)
			switch f.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				x := int64(v)
				if f.OverflowInt(x) {
					return Errorf("count value %d overflows field %s of type %s", v, s.Name(), s.RType())
				}
				return setInt(s, x, v)
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				if v < 0 {
					return Errorf("count value %d cannot be negative for field %s of type %s", v, s.Name(), s.RType())
				}
				x := uint64(v)
				if f.OverflowUint(x) {
					return Errorf("count value %d overflows field %s of type %s", v, s.Name(), s.RType())
				}
				return setUint(s, x, x)
			default:
				return Errorf("count tag is not supported for field %s of kind %s", s.Name(), s.Kind())
			}
		},
		AnyFunc: func(s StructField, v string) error {
			if anyCallback == nil {
				return nil
			}
			err := anyCallback(
				s,
				v,
				func() reflect.Value { return fv(s) },
			)
			if err == nil {
				notify(s, fv(s).Interface())
			}
			return err
		},
	}, nil
}
