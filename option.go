package structconfig

import "log/slog"

type config struct {
	anyCallback  AnyCallbackFunc
	anyEqual     AnyEqualFunc
	prefix       string
	envPrefix    string
	arguments    []string
	hasArguments bool
	logger       *slog.Logger
}

func (c *config) apply(opt ...Option) {
	for _, x := range opt {
		x(c)
	}
}

// Option configures [New], [StructConfig.FromEnv], [NewMerger], or [NewConfigWithMerge].
// Options not applicable to a given constructor or method are ignored.
type Option func(*config)

// WithAnyCallback sets a custom parser/setter for fields whose type is not
// natively supported (routed to Any).
// Applies to [New], [StructConfig.FromEnv], [NewMerger], and [NewConfigWithMerge] (env step).
func WithAnyCallback(v AnyCallbackFunc) Option {
	return func(c *config) {
		c.anyCallback = v
	}
}

// WithAnyEqual sets a custom equality function for comparing fields routed to Any
// during merging.
// Applies to [NewMerger].
func WithAnyEqual(v AnyEqualFunc) Option {
	return func(c *config) {
		c.anyEqual = v
	}
}

// WithPrefix prepends v to all struct tag keys (such as "name", "default",
// "usage", "short", "count", "split", "sep", and "secret").
// Applies to [New] and [NewMerger].
func WithPrefix(v string) Option {
	return func(c *config) {
		c.prefix = v
	}
}

// WithEnvPrefix prepends v to environment variable names before normalization
// without affecting command-line flag names.
// Applies to [New], [StructConfig.FromEnv], and [NewConfigWithMerge].
func WithEnvPrefix(v string) Option {
	return func(c *config) {
		c.envPrefix = v
	}
}

// WithArguments sets the command-line argument slice to parse instead of os.Args[1:].
// Applies to [NewConfigWithMerge].
func WithArguments(v []string) Option {
	return func(c *config) {
		c.arguments = v
		c.hasArguments = true
	}
}

// WithLogger sets a *slog.Logger to log field population and merge decisions at Debug level.
// Applies to [New], [StructConfig.FromEnv], [NewMerger], and [NewConfigWithMerge] (env step).
//
// Security note: Debug logs emit field values in plaintext unless the field is
// tagged with `secret:"true"`, which redacts the logged value as "[REDACTED]".
func WithLogger(v *slog.Logger) Option {
	return func(c *config) {
		c.logger = v
	}
}
