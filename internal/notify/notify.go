// Package notify delivers local notifications: stored in the database (shown in the console)
// and, on Windows, displayed in the open user sessions (msg.exe) for critical events.
package notify

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Notifier sends notifications.
type Notifier struct {
	Store   *store.Store
	Log     *logx.Logger
	R       sysexec.Runner
	Desktop func() bool // desktop popups enabled
	mu      sync.Mutex
	last    map[string]time.Time
}

// Notify records a notification (deduplicated per title for 10 minutes).
func (n *Notifier) Notify(ctx context.Context, level, title, msg string) {
	n.mu.Lock()
	if n.last == nil {
		n.last = map[string]time.Time{}
	}
	if t, ok := n.last[title+msg]; ok && time.Since(t) < 10*time.Minute {
		n.mu.Unlock()
		return
	}
	n.last[title+msg] = time.Now()
	n.mu.Unlock()
	n.Store.AddNotification(ctx, level, title, msg)
	if n.Log != nil {
		n.Log.Log(level, "notification", title+" — "+msg)
	}
	if runtime.GOOS == "windows" && (level == "critical" || level == "error") && n.Desktop != nil && n.Desktop() && n.R != nil {
		text := "MARWA SERVER MANAGER\n" + title + "\n" + msg
		if len(text) > 240 {
			text = text[:240]
		}
		go n.R.Run(context.Background(), "msg.exe", "*", "/TIME:60", text)
	}
}
