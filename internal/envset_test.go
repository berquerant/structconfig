package internal_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/berquerant/structconfig/internal"
	"github.com/stretchr/testify/assert"
)

func TestEnvReceptor(t *testing.T) {
	type CustomVal struct {
		N int
	}
	type T struct {
		B         bool      `name:"eb"`
		I         int       `name:"ei"`
		U         uint      `name:"eu"`
		F         float32   `name:"ef"`
		S         string    `name:"es" default:"str"`
		NoDefault int       `name:"eno_default"`
		Slice     []int     `name:"eslice"`
		Custom    CustomVal `name:"ecustom"`
		Ignore    []int     `name:"-"`
	}

	envs := map[string]string{
		"EB": "true",
		"EI": "1",
		"EU": "10",
		"EF": "1.1",
		// ENO_DEFAULT is not defined
		"ESLICE":  "1,2",
		"ECUSTOM": `{"N":7}`,
		"IGNORE":  "1",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}

	want := T{
		B:      true,
		I:      1,
		U:      10,
		F:      1.1,
		S:      "str",
		Slice:  []int{1, 2},
		Custom: CustomVal{N: 7},
	}

	var (
		got            T
		callbackCalled bool
	)

	r, err := internal.EnvReceptor(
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
		"",
		nil,
	)

	assert.Nil(t, err)

	typ, err := internal.NewType(got, "")
	assert.Nil(t, err)

	assert.Nil(t, typ.Accept(r))
	assert.True(t, callbackCalled)
	assert.Equal(t, want, got)
}

func TestEnvReceptor_WithPrefix(t *testing.T) {
	type T struct {
		Port int    `name:"port"`
		Host string `name:"host" default:"localhost"`
	}

	envs := map[string]string{
		"MY_APP_PORT": "8080",
		"PORT":        "3000",
	}
	for k, v := range envs {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envs {
			os.Unsetenv(k)
		}
	}()

	var got T
	r, err := internal.EnvReceptor(
		&got,
		nil,
		"my_app_",
		nil,
	)
	assert.Nil(t, err)

	typ, err := internal.NewType(got, "")
	assert.Nil(t, err)

	assert.Nil(t, typ.Accept(r))
	assert.Equal(t, 8080, got.Port)
	assert.Equal(t, "localhost", got.Host)
}
