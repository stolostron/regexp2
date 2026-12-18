package regexp2

import (
	"errors"
	"strings"
	"testing"
)

func TestBacktrackingStackLimitOrdinaryPatterns(t *testing.T) {
	input := strings.Repeat("abc", 1000) + "d"

	re := MustCompile(`(a|b|c)+d`, 0)
	matched, err := re.MatchString(input)
	if err != nil || !matched {
		t.Fatalf("MatchString with the default limit = %v, %v; want true, nil", matched, err)
	}

	limited := MustCompile(`(a|b|c)+d`, 0)
	limited.MaxBacktrackingStackSize = 128
	matched, err = limited.MatchString(input)
	if matched || !errors.Is(err, ErrBacktrackingStackLimit) {
		t.Fatalf("MatchString with a small limit = %v, %v; want false, %v", matched, err, ErrBacktrackingStackLimit)
	}
}
