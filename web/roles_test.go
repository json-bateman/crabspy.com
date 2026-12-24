package web

import (
	"testing"

	"crabspy"
)

func TestAssignRolesEveryNonSpyGetsARole(t *testing.T) {
	const spyID = 3
	roles := crabspy.Locations[0].Roles // 7 roles
	generic := roles[len(roles)-1]

	// 12 players: 11 non-spies, more than the 7 distinct roles.
	ids := make([]int64, 12)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	got := assignRoles(roles, ids, spyID)

	if _, ok := got["3"]; ok {
		t.Errorf("spy was assigned a role: %q", got["3"])
	}
	if len(got) != 11 {
		t.Fatalf("assigned %d roles, want 11 (one per non-spy)", len(got))
	}

	counts := map[string]int{}
	for id, role := range got {
		if role == "" {
			t.Errorf("player %s got an empty role", id)
		}
		counts[role]++
	}
	for _, r := range roles[:len(roles)-1] {
		if counts[r] != 1 {
			t.Errorf("role %q used %d times, want exactly 1", r, counts[r])
		}
	}
	// 6 specific roles used once each, so the other 5 players share the generic one.
	if counts[generic] != 5 {
		t.Errorf("generic role %q used %d times, want 5", generic, counts[generic])
	}
}
