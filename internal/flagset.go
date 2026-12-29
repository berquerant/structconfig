package internal

import "errors"

func FlagSetReceptor(typedReceptor TypedReceptor) *PairsReceptor {
	get := func(s StructField) (string, error) {
		if v, ok := s.Tag().Default(); ok {
			return v, nil
		}
		// tell to pass default value when default tag value is missing
		return "", ErrParseAsDefault
	}
	r := PairsSynthReceptor(get, NewConv(), typedReceptor)
	r.StringSlicePair = NewParsePair(
		func(s StructField) ([]string, error) {
			x, err := get(s)
			switch {
			case err == nil:
				return ParseStringSlice(x, s.Tag().Split(), s.Tag().Sep())
			case errors.Is(err, ErrParseAsDefault):
				return nil, nil
			default:
				return nil, err
			}
		},
		typedReceptor.StringSlice,
	)
	return r
}
