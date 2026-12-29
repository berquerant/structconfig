package internal_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/berquerant/structconfig/internal"
	"github.com/stretchr/testify/assert"
)

func TestDefaultReceptor(t *testing.T) {
	type CustomVal struct {
		N int
	}
	type T struct {
		B         bool      `default:"true"`
		I         int       `default:"1"`
		U         uint      `default:"10"`
		F         float32   `default:"1.1"`
		S         string    `default:"str"`
		NoDefault int
		Slice     []int     `default:"1,2"`
		Custom    CustomVal `default:"{\"N\":42}"`
	}

	want := T{
		B:      true,
		I:      1,
		U:      10,
		F:      1.1,
		S:      "str",
		Slice:  []int{1, 2},
		Custom: CustomVal{N: 42},
	}

	var (
		got            T
		callbackCalled bool
	)

	r, err := internal.DefaultReceptor(
		&got,
		func(_ internal.StructField, v string, fv func() reflect.Value) error {
			callbackCalled = true
			var cv CustomVal
			if err := json.Unmarshal([]byte(v), &cv); err != nil {
				return err
			}
			fv().Set(reflect.ValueOf(cv))
			return nil
		},
		nil,
	)
	assert.Nil(t, err)

	typ, err := internal.NewType(got, "")
	assert.Nil(t, err)

	assert.Nil(t, typ.Accept(r))
	assert.True(t, callbackCalled)
	assert.Equal(t, want, got)
}
