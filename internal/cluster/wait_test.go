package cluster

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// recordTB keeps the message a wait fails with instead of failing the test.
type recordTB struct {
	testing.TB
	failed string
}

func (r *recordTB) Helper() {}

func (r *recordTB) Fatalf(format string, args ...any) { r.failed = fmt.Sprintf(format, args...) }

// A wait over an env that times out fails with what it waited for and each live
// member's id, Raft state and applied index, so the failure shows where every
// member stood.
func TestAnEnvWaitThatTimesOutNamesEachMember(t *testing.T) {
	e := newEnv(t, controlSpec(), fastTiming())
	e.start("a1", svcAI)
	e.start("b1", svcIO)
	rec := &recordTB{TB: t}
	e.waitOrFail(rec, 50*time.Millisecond, "a condition that never holds", func() bool { return false })
	for _, want := range []string{"waiting for a condition that never holds", "a1[", "b1[", "idx="} {
		if !strings.Contains(rec.failed, want) {
			t.Fatalf("timeout message %q lacks %q", rec.failed, want)
		}
	}
}
