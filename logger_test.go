package structconfig_test

import (
	"bytes"
	"log/slog"
	"os"
	"testing"

	"github.com/berquerant/structconfig"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	type Config struct {
		Host string `name:"host" default:"localhost"`
		Port int    `name:"port" default:"8080"`
	}

	t.Run("LevelInfo filters out debug logs", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

		sc := structconfig.New[Config](structconfig.WithLogger(logger))
		var cfg Config
		err := sc.FromDefault(&cfg)
		assert.NoError(t, err)
		assert.Empty(t, buf.String(), "Info level should not log debug level structconfig messages")
	})

	t.Run("FromDefault logging at Debug level", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

		sc := structconfig.New[Config](structconfig.WithLogger(logger))
		var cfg Config
		err := sc.FromDefault(&cfg)
		assert.NoError(t, err)
		assert.Equal(t, "localhost", cfg.Host)
		assert.Equal(t, 8080, cfg.Port)

		logOutput := buf.String()
		assert.Contains(t, logOutput, "level=DEBUG")
		assert.Contains(t, logOutput, "structconfig: set field")
		assert.Contains(t, logOutput, "source=default")
		assert.Contains(t, logOutput, "field=Host")
		assert.Contains(t, logOutput, "value=localhost")
		assert.Contains(t, logOutput, "field=Port")
		assert.Contains(t, logOutput, "value=8080")
	})

	t.Run("FromEnv logging at Debug level", func(t *testing.T) {
		os.Setenv("HOST", "127.0.0.1")
		defer os.Unsetenv("HOST")

		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

		sc := structconfig.New[Config](structconfig.WithLogger(logger))
		var cfg Config
		err := sc.FromEnv(&cfg)
		assert.NoError(t, err)
		assert.Equal(t, "127.0.0.1", cfg.Host)
		assert.Equal(t, 8080, cfg.Port)

		logOutput := buf.String()
		assert.Contains(t, logOutput, "level=DEBUG")
		assert.Contains(t, logOutput, "source=env")
		assert.Contains(t, logOutput, "env_var=HOST")
		assert.Contains(t, logOutput, "value=127.0.0.1")
		assert.Contains(t, logOutput, "source=default")
		assert.Contains(t, logOutput, "field=Port")
	})

	t.Run("FromFlags logging at Debug level", func(t *testing.T) {
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		sc := structconfig.New[Config](structconfig.WithLogger(nil))
		assert.NoError(t, sc.SetFlags(fs))
		assert.NoError(t, fs.Parse([]string{"--host", "example.com"}))

		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		scWithLogger := structconfig.New[Config](structconfig.WithLogger(logger))

		var cfg Config
		err := scWithLogger.FromFlags(&cfg, fs)
		assert.NoError(t, err)
		assert.Equal(t, "example.com", cfg.Host)

		logOutput := buf.String()
		assert.Contains(t, logOutput, "level=DEBUG")
		assert.Contains(t, logOutput, "source=flag")
		assert.Contains(t, logOutput, "flag=host")
		assert.Contains(t, logOutput, "value=example.com")
		assert.Contains(t, logOutput, "changed=true")
	})

	t.Run("Merger logging at Debug level", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

		merger := structconfig.NewMerger[Config](structconfig.WithLogger(logger))

		left := Config{Host: "left-host", Port: 8080}
		right := Config{Host: "localhost", Port: 9000}

		merged, err := merger.Merge(left, right)
		assert.NoError(t, err)
		assert.Equal(t, "left-host", merged.Host)
		assert.Equal(t, 9000, merged.Port)

		logOutput := buf.String()
		assert.Contains(t, logOutput, "level=DEBUG")
		assert.Contains(t, logOutput, "structconfig: merged field")
		assert.Contains(t, logOutput, "field=Host")
		assert.Contains(t, logOutput, "source=left")
		assert.Contains(t, logOutput, "field=Port")
		assert.Contains(t, logOutput, "source=right")
	})
}

func TestLogger_SecretRedaction(t *testing.T) {
	type Config struct {
		Host   string `name:"host" default:"localhost"`
		APIKey string `name:"api_key" default:"default-secret-val" secret:"true"`
	}

	t.Run("FromDefault redacts secret field", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		sc := structconfig.New[Config](structconfig.WithLogger(logger))

		var cfg Config
		assert.NoError(t, sc.FromDefault(&cfg))
		assert.Equal(t, "default-secret-val", cfg.APIKey)

		out := buf.String()
		assert.Contains(t, out, "field=Host")
		assert.Contains(t, out, "value=localhost")
		assert.Contains(t, out, "field=APIKey")
		assert.Contains(t, out, "value=[REDACTED]")
		assert.NotContains(t, out, "default-secret-val")
	})

	t.Run("FromEnv redacts secret field", func(t *testing.T) {
		t.Setenv("API_KEY", "env-super-secret")
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		sc := structconfig.New[Config](structconfig.WithLogger(logger))

		var cfg Config
		assert.NoError(t, sc.FromEnv(&cfg))
		assert.Equal(t, "env-super-secret", cfg.APIKey)

		out := buf.String()
		assert.Contains(t, out, "field=APIKey")
		assert.Contains(t, out, "value=[REDACTED]")
		assert.NotContains(t, out, "env-super-secret")
	})

	t.Run("FromFlags redacts secret field", func(t *testing.T) {
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		sc := structconfig.New[Config](structconfig.WithLogger(logger))
		assert.NoError(t, sc.SetFlags(fs))
		assert.NoError(t, fs.Parse([]string{"--api_key", "flag-super-secret"}))

		var cfg Config
		assert.NoError(t, sc.FromFlags(&cfg, fs))
		assert.Equal(t, "flag-super-secret", cfg.APIKey)

		out := buf.String()
		assert.Contains(t, out, "field=APIKey")
		assert.Contains(t, out, "value=[REDACTED]")
		assert.NotContains(t, out, "flag-super-secret")
	})

	t.Run("Merger redacts secret field", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		merger := structconfig.NewMerger[Config](structconfig.WithLogger(logger))

		merged, err := merger.Merge(
			Config{Host: "localhost", APIKey: "default-secret-val"},
			Config{Host: "localhost", APIKey: "merged-super-secret"},
		)
		assert.NoError(t, err)
		assert.Equal(t, "merged-super-secret", merged.APIKey)

		out := buf.String()
		assert.Contains(t, out, "field=APIKey")
		assert.Contains(t, out, "value=[REDACTED]")
		assert.NotContains(t, out, "merged-super-secret")
	})
}
