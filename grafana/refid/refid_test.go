package refid

import "testing"

func TestCheck(t *testing.T) {
	good := []string{"health", "not_reporting", "load15", "tcp_activeopens", "committed_as", "directmap2m"}
	bad := []string{"A", "C", "a", "b2", "", "Health", "not-reporting", "_x", "x_", "rx__drop", "2xx"}
	for _, ref := range good {
		if err := Check(ref); err != nil {
			t.Errorf("%q: want accepted, got %v", ref, err)
		}
	}
	for _, ref := range bad {
		if Check(ref) == nil {
			t.Errorf("%q: want rejected", ref)
		}
	}
}
