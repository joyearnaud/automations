package notify

import (
	"testing"
	"time"
)

// The zero OsaScript is the production one: the system's osascript under
// the ten-second guard delay.
func TestOsaScript_defaults(t *testing.T) {
	o := OsaScript{}
	if o.path() != OsaScriptPath || o.timeout() != DefaultTimeout {
		t.Errorf("zero OsaScript: %q, %s; want %q, %s", o.path(), o.timeout(), OsaScriptPath, DefaultTimeout)
	}
	o = OsaScript{Path: "/x/osascript", Timeout: time.Second}
	if o.path() != "/x/osascript" || o.timeout() != time.Second {
		t.Errorf("explicit values ignored: %q, %s", o.path(), o.timeout())
	}
}
