// Package gatewaylog adapts Beego's logs package to the shared slog JSON handler so
// that existing `logs.*` calls emit structured JSON through slog with no call-site
// changes, keeping a single log format on stdout.
package gatewaylog

import (
	"context"
	"log/slog"

	"github.com/beego/beego/v2/core/logs"
)

// SlogJSONAdapter implements logs.Logger by forwarding every message to the slog
// default logger. It is registered and enabled in main.go.
type SlogJSONAdapter struct{}

func (a *SlogJSONAdapter) Init(config string) error       { return nil }
func (a *SlogJSONAdapter) Destroy()                       {}
func (a *SlogJSONAdapter) Flush()                         {}
func (a *SlogJSONAdapter) SetFormatter(logs.LogFormatter) {}

// WriteMsg re-emits a Beego log message via slog. Beego performs its own level
// filtering, while slog performs final filtering based on its configured level.
func (a *SlogJSONAdapter) WriteMsg(lm *logs.LogMsg) error {
	slog.Log(context.Background(), mapLevel(lm.Level), lm.Msg,
		slog.String("service", "gateway"))
	return nil
}

func mapLevel(level int) slog.Level {
	switch level {
	case logs.LevelEmergency, logs.LevelAlert, logs.LevelCritical, logs.LevelError:
		return slog.LevelError
	case logs.LevelWarning:
		return slog.LevelWarn
	case logs.LevelNotice, logs.LevelInfo:
		return slog.LevelInfo
	case logs.LevelDebug:
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

// Ensure the adapter satisfies the Beego logs.Logger interface.
var _ logs.Logger = (*SlogJSONAdapter)(nil)
