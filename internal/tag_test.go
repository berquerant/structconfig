package internal_test

import (
	"reflect"
	"testing"

	"github.com/berquerant/structconfig/internal"
	"github.com/stretchr/testify/assert"
)

func TestTag(t *testing.T) {
	type A struct {
		T1 int `name:"t1"`
		T2 int `name:"t2" usage:"t2usage"`
		T3 int `name:"t3" default:"1"`
		T4 int `aname:"t4" ashort:"t"`
		T5 int
		T6 int `name:"-"`
		T7 int `name:"t7" count:"true"`
		T8 []string `name:"t8" split:"true" sep:";"`
		T9 []string `name:"t9" split:"false"`
		T10 []string `name:"t10"`
		T11 string   `name:"t11" secret:"true"`
		T12 string   `name:"t12" secret:"false"`
		T13 string   `aname:"t13" asecret:"true"`
	}

	v := reflect.TypeFor[A]()

	t.Run("T1", func(t *testing.T) {
		x := internal.NewTag(v.Field(0).Tag, "")
		name, ok := x.Name()
		assert.True(t, ok)
		assert.Equal(t, "t1", name)
	})
	t.Run("T2", func(t *testing.T) {
		x := internal.NewTag(v.Field(1).Tag, "")
		name, ok := x.Name()
		assert.True(t, ok)
		assert.Equal(t, "t2", name)
		assert.Equal(t, "t2usage", x.Usage())
		_, ok = x.Default()
		assert.False(t, ok)
	})
	t.Run("T3", func(t *testing.T) {
		x := internal.NewTag(v.Field(2).Tag, "")
		name, ok := x.Name()
		assert.True(t, ok)
		assert.Equal(t, "t3", name)
		dv, ok := x.Default()
		assert.True(t, ok)
		assert.Equal(t, "1", dv)
		_, ok = x.Short()
		assert.False(t, ok)
	})
	t.Run("T4", func(t *testing.T) {
		x := internal.NewTag(v.Field(3).Tag, "a")
		name, ok := x.Name()
		assert.True(t, ok)
		assert.Equal(t, "t4", name)
		sv, ok := x.Short()
		assert.True(t, ok)
		assert.Equal(t, "t", sv)
	})
	t.Run("T5", func(t *testing.T) {
		x := internal.NewTag(v.Field(4).Tag, "")
		_, ok := x.Name()
		assert.False(t, ok)
	})
	t.Run("T6", func(t *testing.T) {
		x := internal.NewTag(v.Field(5).Tag, "")
		_, ok := x.Name()
		assert.False(t, ok)
	})
	t.Run("T7", func(t *testing.T) {
		x := internal.NewTag(v.Field(6).Tag, "")
		assert.True(t, x.Count())
	})
	t.Run("T8", func(t *testing.T) {
		x := internal.NewTag(v.Field(7).Tag, "")
		assert.True(t, x.Split())
		assert.Equal(t, ";", x.Sep())
	})
	t.Run("T9", func(t *testing.T) {
		x := internal.NewTag(v.Field(8).Tag, "")
		assert.False(t, x.Split())
		assert.Equal(t, ",", x.Sep())
	})
	t.Run("T10", func(t *testing.T) {
		x := internal.NewTag(v.Field(9).Tag, "")
		assert.False(t, x.Split())
		assert.Equal(t, ",", x.Sep())
		assert.False(t, x.Secret())
	})
	t.Run("T11", func(t *testing.T) {
		x := internal.NewTag(v.Field(10).Tag, "")
		assert.True(t, x.Secret())
	})
	t.Run("T12", func(t *testing.T) {
		x := internal.NewTag(v.Field(11).Tag, "")
		assert.False(t, x.Secret())
	})
	t.Run("T13", func(t *testing.T) {
		x := internal.NewTag(v.Field(12).Tag, "a")
		assert.True(t, x.Secret())
	})
}
