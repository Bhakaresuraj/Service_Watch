package monitoring

import "testing"

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name    string
		current string
		fail    int
		recover int
		recent  []string // newest first
		want    string
	}{
		{"new service, first success", "UNKNOWN", 3, 2, []string{"UP"}, "UP"},
		{"new service, one failure", "UNKNOWN", 3, 2, []string{"DOWN"}, "UNKNOWN"},
		{"new service, three failures", "UNKNOWN", 3, 2, []string{"DOWN", "DOWN", "DOWN"}, "DOWN"},
		{"up, one failure is ignored", "UP", 3, 2, []string{"DOWN", "UP", "UP"}, "UP"},
		{"up, two failures are ignored", "UP", 3, 2, []string{"DOWN", "DOWN", "UP"}, "UP"},
		{"up, three failures go down", "UP", 3, 2, []string{"DOWN", "DOWN", "DOWN"}, "DOWN"},
		{"failures must be consecutive", "UP", 3, 2, []string{"DOWN", "UP", "DOWN", "DOWN"}, "UP"},
		{"down, one success is not enough", "DOWN", 3, 2, []string{"UP", "DOWN", "DOWN"}, "DOWN"},
		{"down, two successes recover", "DOWN", 3, 2, []string{"UP", "UP", "DOWN"}, "UP"},
		{"down, flapping stays down", "DOWN", 3, 2, []string{"UP", "DOWN", "UP"}, "DOWN"},
		{"threshold of one", "UP", 1, 1, []string{"DOWN"}, "DOWN"},
		{"no history keeps status", "UP", 3, 2, nil, "UP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(tt.current, tt.fail, tt.recover, tt.recent)
			if got != tt.want {
				t.Errorf("Evaluate() = %s, want %s", got, tt.want)
			}
		})
	}
}
