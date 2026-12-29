// Package structconfig maps default values, environment variables, and
// command-line flags (via github.com/spf13/pflag) to Go struct fields using
// struct tags, and merges configuration structs in priority order.
package structconfig

import (
	"log/slog"
	"reflect"

	"github.com/berquerant/structconfig/internal"
	"github.com/spf13/pflag"
)

const (
	TagName    = internal.TagName
	TagUsage   = internal.TagUsage
	TagDefault = internal.TagDefault
	TagShort   = internal.TagShort
	TagCount   = internal.TagCount
	TagSplit   = internal.TagSplit
	TagSep     = internal.TagSep
	TagSecret  = internal.TagSecret
)

var (
	ErrStructConfig     = internal.ErrStructConfig
	ErrNotStruct        = internal.ErrNotStruct
	ErrNotStructPointer = internal.ErrNotStructPointer
)

type (
	StructField      = internal.StructField
	Type             = internal.Type
	Tag              = internal.Tag
	EnvVar           = internal.EnvVar
	Receptor         = internal.Receptor
	BoolReceptor     = internal.BoolReceptor
	IntReceptor      = internal.IntReceptor
	UintReceptor     = internal.UintReceptor
	FloatReceptor    = internal.FloatReceptor
	StringReceptor   = internal.StringReceptor
	SliceReceptor    = internal.SliceReceptor
	DurationReceptor = internal.DurationReceptor
	TimeReceptor     = internal.TimeReceptor
	CountReceptor    = internal.CountReceptor
	AnyReceptor      = internal.AnyReceptor
	AnyCallbackFunc  = func(StructField, string, func() reflect.Value) error
	AnyEqualFunc     = func(left, right any) (bool, error)
	Unsigned         = internal.Unsigned
	Supported        = internal.Supported
)

func IsSupportedKind(k reflect.Kind) bool         { return internal.IsSupportedKind(k) }
func NewType(v any, prefix string) (*Type, error) { return internal.NewType(v, prefix) }

type Merger[T any] struct {
	*internal.Merger[T]
}

// NewMerger returns a new Merger.
//
// Supported options:
//   - [WithAnyCallback]: parses the "default" tag value for fields routed to Any.
//   - [WithAnyEqual]: reports whether left equals right for fields routed to Any.
//   - [WithPrefix]: prepends a prefix to all struct tag keys (e.g. "name", "default", "secret").
//   - [WithLogger]: logs merge decisions at Debug level (fields tagged with secret:"true" are redacted).
func NewMerger[T any](opt ...Option) *Merger[T] {
	var c config
	c.apply(opt...)

	return &Merger[T]{
		internal.NewMerger[T](
			c.anyCallback,
			c.anyEqual,
			c.prefix,
			c.logger,
		),
	}
}

// Merge values based on the 'default' tag values.
// For each field with 'name' and 'default' tags, if the right value is not the default, use it; if not, use the left value.
// If that is also the default, set the default value. Return this instance.
func (m *Merger[T]) Merge(left, right T) (T, error) {
	return m.Merger.Merge(left, right)
}

// New returns a new StructConfig.
//
// Supported options:
//   - [WithAnyCallback]: parses and sets values for fields routed to Any across FromDefault, FromEnv, and FromFlags.
//   - [WithPrefix]: prepends a prefix to all struct tag keys ("name", "short", "default", "usage", "count", "split", "sep", "secret").
//   - [WithEnvPrefix]: prepends a prefix to environment variable names in FromEnv.
//   - [WithLogger]: logs field population at Debug level (fields tagged with secret:"true" are redacted).
func New[T any](opt ...Option) *StructConfig[T] {
	var c config
	c.apply(opt...)

	return &StructConfig[T]{
		anyCallback: c.anyCallback,
		prefix:      c.prefix,
		envPrefix:   c.envPrefix,
		logger:      c.logger,
	}
}

type StructConfig[T any] struct {
	anyCallback AnyCallbackFunc
	prefix      string
	envPrefix   string
	logger      *slog.Logger
}

func (sc StructConfig[T]) newType() (*Type, error) {
	var t T
	return NewType(t, sc.prefix)
}

func (sc StructConfig[T]) from(r Receptor) error {
	typ, err := sc.newType()
	if err != nil {
		return err
	}
	return typ.Accept(r)
}

// FromDefault sets "default" tag values to v.
func (sc StructConfig[T]) FromDefault(v *T) error {
	r, err := internal.DefaultReceptor(v, sc.anyCallback, sc.logger)
	if err != nil {
		return err
	}
	return sc.from(r)
}

// FromEnv sets environment variable values to v.
//
// Environment variable name will be
//
//	NewEnvVar(envPrefix + "name tag value").String()
//
// All '.' and '-' will be replaced with '_', making it all uppercase.
func (sc StructConfig[T]) FromEnv(v *T, opt ...Option) error {
	c := config{
		envPrefix:   sc.envPrefix,
		anyCallback: sc.anyCallback,
		logger:      sc.logger,
	}
	c.apply(opt...)

	r, err := internal.EnvReceptor(v, c.anyCallback, c.envPrefix, c.logger)
	if err != nil {
		return err
	}
	return sc.from(r)
}

// FromFlags sets values to v from command-line flags.
//
// Flag name is from "name" tag value.
func (sc StructConfig[T]) FromFlags(v *T, fs *pflag.FlagSet) error {
	r, err := internal.PFlagGetReceptor(v, fs, sc.anyCallback, sc.logger)
	if err != nil {
		return err
	}
	return sc.from(r)
}

// SetFlags sets command-line flags.
//
// Flag name is from "name" tag value.
// Flag shorthand is from "short" tag value.
// Flag default value is from "default" tag value.
// Flag usage is from "usage" tag value.
func (sc StructConfig[T]) SetFlags(fs *pflag.FlagSet) error {
	r := internal.PFlagSetReceptor(fs)
	return sc.from(r)
}
