package door

import (
	"time"

	"substation/internal/store"
)

// ResolveGrants picks the highest-priority grant that is valid at now.
// Temporary grants expire and the resolution falls back to the permanent
// grant afterwards.
func ResolveGrants(grants []store.DoorGrant, now time.Time) (store.DoorGrant, bool) {
	var best store.DoorGrant
	found := false
	for _, g := range grants {
		if !g.Active {
			continue
		}
		if !validAt(g, now) {
			continue
		}
		if !found || g.Priority > best.Priority {
			best = g
			found = true
		}
	}
	return best, found
}

func validAt(g store.DoorGrant, now time.Time) bool {
	if now.Before(g.ValidFrom) {
		return false
	}
	if g.Kind == store.GrantTemporary && !g.ValidUntil.IsZero() && !now.Before(g.ValidUntil) {
		return false
	}
	return true
}
