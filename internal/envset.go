package internal

import "reflect"

// EnvReceptor sets environment variable value to the struct field.
//
// ptr should be a pointer of struct.
func EnvReceptor(
	ptr any,
	anyCallback func(StructField, string, func() reflect.Value) error,
	envPrefix string,
) (*PairsReceptor, error) {
	get := func(s StructField) (string, error) {
		name, ok := s.Tag().Name()
		if !ok {
			// ignore the field
			return "", ErrSkipParse
		}
		envVar := NewEnvVar(envPrefix + name)
		if v, ok := envVar.Get(); ok {
			return v, nil
		}
		if v, ok := s.Tag().Default(); ok {
			return v, nil
		}
		return "", ErrSkipParse
	}

	return SetReceptor(
		ptr,
		get,
		NewConv(),
		anyCallback,
	)
}
