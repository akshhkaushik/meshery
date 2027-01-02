package handlers

import (
	"encoding/base64"
	"testing"
)

func TestIsValidMeshSyncResourceIDCompositeInputs(t *testing.T) {
	encode := func(value string) string {
		return base64.StdEncoding.EncodeToString([]byte(value))
	}

	cases := []struct {
		name string
		id   string
		want bool
	}{
		{name: "generated namespaced shape", id: encode("cluster-1.Pod.v1.default.pod-1"), want: true},
		{name: "generated cluster-scoped shape", id: encode("cluster-1.Node.v1..node-1"), want: true},
		{name: "malformed all-empty components", id: encode("....."), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isValidMeshSyncResourceID(tc.id)
			result := "rejected"
			if got {
				result = "accepted"
			}
			t.Logf("id=%s validator=%s", tc.id, result)
			if got != tc.want {
				t.Errorf("isValidMeshSyncResourceID(%q) = %s, want %s", tc.id, result, map[bool]string{true: "accepted", false: "rejected"}[tc.want])
			}
		})
	}
}
