package service

import (
	"context"
	"time"
)

// KrillChannelHealth reports admission for a single strictly isolated group.
// It queries the persisted account state and does not select or probe an account.
func (s *OpenAIGatewayService) KrillChannelHealth(ctx context.Context, groupID *int64) (string, error) {
	if !s.krillStrictGroupIsolation(groupID) {
		return "", nil
	}
	accounts, err := s.accountRepo.ListByGroup(ctx, *groupID)
	if err != nil {
		return "", err
	}
	return krillChannelHealth(accounts), nil
}

func krillChannelHealth(accounts []Account) string {
	state := "unavailable"
	now := time.Now()
	for i := range accounts {
		account := &accounts[i]
		if account.Platform != PlatformOpenAI {
			continue
		}
		if account.IsSchedulable() {
			return "available"
		}
		recoveryEnabled, _ := account.Credentials[Krill403RecoveryEnabled].(bool)
		_, held := parseKrill403Hold(account.TempUnschedulableReason)
		if account.IsActive() && account.Schedulable && recoveryEnabled && held &&
			(account.ExpiresAt == nil || account.ExpiresAt.After(now)) {
			state = "recovery_pending"
		}
	}
	return state
}
