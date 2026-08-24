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

// validAt reports whether the grant is in effect at now. A grant must have
// started (now >= ValidFrom). Permanent grants never lapse, so a lapsed
// temporary grant is dropped here and ResolveGrants falls back to the next
// highest-priority valid grant. A zero ValidUntil means no upper bound.
func validAt(g store.DoorGrant, now time.Time) bool {
	if now.Before(g.ValidFrom) {
		return false
	}
	// Permanent grants never expire.
	if g.Kind == store.GrantPermanent {
		return true
	}
	// A temporary grant lapses once now passes its ValidUntil.
	if !g.ValidUntil.IsZero() && now.After(g.ValidUntil) {
		return false
	}
	return true
}
