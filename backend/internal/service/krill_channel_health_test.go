package service

import (
	"testing"
	"time"
)

func TestKrillChannelHealth(t *testing.T) {
	healthy := Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true}
	held := healthy
	held.Credentials = map[string]any{Krill403RecoveryEnabled: true}
	held.TempUnschedulableReason = `{"kind":"krill_403_recovery_v1","status_code":403,"triggered_at":1,"next_probe_at":2}`
	expired := time.Now().Add(-time.Hour)
	held.TempUnschedulableUntil = &expired
	paused := held
	paused.Schedulable = false
	otherPlatform := healthy
	otherPlatform.Platform = PlatformAnthropic
	for _, tc := range []struct {
		name     string
		accounts []Account
		want     string
	}{
		{"empty", nil, "unavailable"},
		{"healthy", []Account{healthy}, "available"},
		{"durable hold after temporary timer", []Account{held}, "recovery_pending"},
		{"separate healthy account", []Account{held, healthy}, "available"},
		{"manual pause", []Account{paused}, "unavailable"},
		{"other platform", []Account{otherPlatform}, "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := krillChannelHealth(tc.accounts); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
