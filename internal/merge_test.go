package internal_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/berquerant/structconfig/internal"
	"github.com/stretchr/testify/assert"
)

func TestMerger(t *testing.T) {
	var errSome = errors.New("Some")

	type CustomVal struct {
		N int
	}

	type T struct {
		I      int       `name:"i" default:"1"`
		S      string    `name:"s" default:"s"`
		II     []int     `name:"ii" default:"1"`
		Custom CustomVal `name:"custom" default:"{\"N\":1}"`
		Ignore int
	}
	defaultValue := T{
		I:      1,
		S:      "s",
		II:     []int{1},
		Custom: CustomVal{N: 1},
	}

	var (
		callbackCalled bool
		eqCalled       bool
	)
	callback := func(s internal.StructField, v string, fv func() reflect.Value) error {
		if s.Name() != "Custom" {
			return errSome
		}
		callbackCalled = true
		var cv CustomVal
		if err := json.Unmarshal([]byte(v), &cv); err != nil {
			return err
		}
		fv().Set(reflect.ValueOf(cv))
		return nil
	}
	eq := func(a, b any) (bool, error) {
		eqCalled = true
		ca, ok := a.(CustomVal)
		if !ok {
			return false, nil
		}
		cb, ok := b.(CustomVal)
		if !ok {
			return false, nil
		}
		return ca == cb, nil
	}

	m := internal.NewMerger[T](
		callback,
		eq,
		"",
		nil,
	)

	for _, tc := range []struct {
		title string
		left  T
		right T
		want  T
	}{
		{
			title: "merge",
			left: T{
				I:      100,
				S:      "s", // default
				II:     []int{100},
				Custom: CustomVal{N: 100},
			},
			right: T{
				I:      1, // default
				S:      "win",
				II:     []int{1},          // default
				Custom: CustomVal{N: 1}, // default
			},
			want: T{
				I:      100,
				S:      "win",
				II:     []int{100},
				Custom: CustomVal{N: 100},
			},
		},
		{
			title: "all right wins",
			left: T{
				I:      100,
				S:      "lost",
				II:     []int{100},
				Custom: CustomVal{N: 100},
			},
			right: T{
				I:      1000,
				S:      "win",
				II:     []int{1000},
				Custom: CustomVal{N: 1000},
			},
			want: T{
				I:      1000,
				S:      "win",
				II:     []int{1000},
				Custom: CustomVal{N: 1000},
			},
		},
		{
			title: "right wins",
			left: T{
				S: "lost",
			},
			right: T{
				S: "changed",
			},
			want: T{
				S: "changed",
			},
		},
		{
			title: "right",
			left:  defaultValue,
			right: T{
				S: "changed",
			},
			want: T{
				S: "changed",
			},
		},
		{
			title: "left",
			left: T{
				I: 100,
			},
			right: defaultValue,
			want: T{
				I: 100,
			},
		},
		{
			title: "all default",
			left:  defaultValue,
			right: defaultValue,
			want:  defaultValue,
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			got, err := m.Merge(tc.left, tc.right)
			assert.Nil(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	assert.True(t, callbackCalled)
	assert.True(t, eqCalled)
}

func TestMerger_TimeEqualAndByteSliceAnyEqual(t *testing.T) {
	t.Run("time.Time compares by instant via Equal across timezones", func(t *testing.T) {
		type Cfg struct {
			At time.Time `name:"at" default:"2026-08-15T12:00:00Z"`
		}
		m := internal.NewMerger[Cfg](nil, nil, "", nil)
		jst := time.FixedZone("JST", 9*3600)
		sameInstantJST := time.Date(2026, 8, 15, 21, 0, 0, 0, jst)
		leftCustom := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

		// right equals default instant (even in JST), so left should win
		got, err := m.Merge(Cfg{At: leftCustom}, Cfg{At: sameInstantJST})
		assert.NoError(t, err)
		assert.True(t, leftCustom.Equal(got.At))
	})

	t.Run("unsupported slice []byte delegates equality to anyEqual", func(t *testing.T) {
		type Cfg struct {
			Data []byte `name:"data" default:"def"`
		}
		anyEqCalled := false
		cb := func(_ internal.StructField, v string, fv func() reflect.Value) error {
			fv().SetBytes([]byte(v))
			return nil
		}
		eq := func(a, b any) (bool, error) {
			anyEqCalled = true
			return bytes.EqualFold(a.([]byte), b.([]byte)), nil
		}

		m := internal.NewMerger[Cfg](cb, eq, "", nil)
		// right is "DEF", which matches default "def" under case-insensitive anyEqual -> left wins
		got, err := m.Merge(Cfg{Data: []byte("left")}, Cfg{Data: []byte("DEF")})
		assert.NoError(t, err)
		assert.True(t, anyEqCalled)
		assert.Equal(t, []byte("left"), got.Data)
	})
}
