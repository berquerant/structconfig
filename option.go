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

// Option configures [StructConfig], [Merger], or [NewConfigWithMerge].
type Option func(*config)

func WithAnyCallback(v AnyCallbackFunc) Option {
	return func(c *config) {
		c.anyCallback = v
	}
}

func WithAnyEqual(v AnyEqualFunc) Option {
	return func(c *config) {
		c.anyEqual = v
	}
}

func WithPrefix(v string) Option {
	return func(c *config) {
		c.prefix = v
	}
}

func WithEnvPrefix(v string) Option {
	return func(c *config) {
		c.envPrefix = v
	}
}

func WithArguments(v []string) Option {
	return func(c *config) {
		c.arguments = v
		c.hasArguments = true
	}
}

func WithLogger(v *slog.Logger) Option {
	return func(c *config) {
		c.logger = v
	}
}
