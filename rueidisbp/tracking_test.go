package rueidisbp

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateClientTrackingBroadcastOptions(t *testing.T) {
	tests := map[string]struct {
		prefixes     []string
		expectedOpts []string
	}{
		"broadcast without prefix": {
			[]string{},
			[]string{"BCAST"},
		},
		"broadcast with prefix": {
			[]string{"test"},
			[]string{"PREFIX", "test", "BCAST"},
		},
		"broadcast with multiple prefixes": {
			[]string{"test1", "test2"},
			[]string{"PREFIX", "test1", "PREFIX", "test2", "BCAST"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			actualOpts := GenerateClientTrackingBroadcastOptions(test.prefixes)
			assert.Equal(t, test.expectedOpts, actualOpts)
		})
	}
}
