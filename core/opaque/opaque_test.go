package opaque

import (
	"fmt"
	"strings"
	"testing"
)

// secret is the shape the finding is about: a document IDENTITY, not its contents.
const secret = "/corpus/OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf"

// TestEveryVerbIsOpaque is the whole claim of this package, and it is asserted by EXECUTION rather than by
// reading fmt's documentation: fmt consults Formatter before Stringer and before reflection, so %#v — the
// one that prints struct fields, and the one a Stringer would NOT have covered — must be opaque too.
func TestEveryVerbIsOpaque(t *testing.T) {
	r := Wrap(secret)
	for _, format := range []string{"%v", "%s", "%q", "%d", "%x", "%#v", "%+v", "%8v", "%-40s"} {
		got := fmt.Sprintf(format, r)
		if strings.Contains(got, secret) {
			t.Errorf("%s LEAKED the mission-derived value: %s", format, got)
		}
		if !strings.Contains(got, "24SPILL-P1") {
			t.Errorf("%s did not render the withheld form: %s", format, got)
		}
	}
	// %T is the one verb fmt answers WITHOUT consulting Formatter — it prints the type name and never the
	// value. Asserted separately rather than excluded silently, so the exception is on the record.
	if got := fmt.Sprintf("%T", r); got != "opaque.Ref" {
		t.Errorf("%%T = %q, want opaque.Ref", got)
	}
	// Through a slice, a map and a struct field — the shapes a caller reaches for without thinking.
	for _, got := range []string{
		fmt.Sprintf("%v", []Ref{r}),
		fmt.Sprintf("%v", map[string]Ref{"k": r}),
		fmt.Sprintf("%+v", struct{ R Ref }{r}),
		fmt.Sprintf("%#v", struct{ R Ref }{r}),
		r.String(),
		fmt.Sprint(r),
		fmt.Sprintln(r),
	} {
		if strings.Contains(got, secret) {
			t.Errorf("LEAKED through a container/Sprint route: %s", got)
		}
	}
}

// TestTheCheckBites is the control: the same assertions over the RAW string must fail every one of them.
// Without it, "no verb leaked" is satisfiable by a test that is not looking at anything (docs/04 #3).
func TestTheCheckBites(t *testing.T) {
	leaked := 0
	for _, format := range []string{"%v", "%s", "%q", "%#v", "%+v"} {
		if strings.Contains(fmt.Sprintf(format, secret), secret) {
			leaked++
		}
	}
	if leaked != 5 {
		t.Fatalf("the leak detector does not bite: only %d/5 raw-string renderings contained the secret, so "+
			"TestEveryVerbIsOpaque proves nothing", leaked)
	}
}

// TestHandleIsStableWithinAProcessAndUnguessableWithoutTheKey.
func TestHandleIsStableAndKeyed(t *testing.T) {
	if Wrap(secret).Handle() != Wrap(secret).Handle() {
		t.Error("two Refs over the same value carry different handles — correlation between the operator's " +
			"channel and the diagnostic channel is then impossible, which is what the handle is for")
	}
	if Wrap(secret).Handle() == Wrap(secret+"x").Handle() {
		t.Error("distinct values collide in one boot")
	}
	// KEYED, not a bare digest: a second key must move the handle. This is the property that stops a
	// filename being confirmed by guessing.
	saved := handleKey
	defer func() { handleKey = saved }()
	before := Wrap(secret).Handle()
	handleKey = mintHandleKey()
	if Wrap(secret).Handle() == before {
		t.Error("the handle does not depend on the key, so it is a bare digest and a low-entropy " +
			"mission-derived value can be confirmed by guessing")
	}
}

func TestRevealIsTheOnlyWayOut(t *testing.T) {
	if got := Wrap(secret).Reveal(); got != secret {
		t.Errorf("Reveal did not return the value: %q", got)
	}
	// And the rendering carries the count 24SPILL-P1's resolution asks for, without an exported accessor.
	if want := fmt.Sprintf("%d bytes", len(secret)); !strings.Contains(fmt.Sprintf("%v", Wrap(secret)), want) {
		t.Errorf("the rendering does not carry %q", want)
	}
}

func TestZeroRefIsEmptyNotBroken(t *testing.T) {
	var r Ref
	got := fmt.Sprintf("%v", r)
	if !strings.Contains(got, "0 bytes") || !strings.Contains(got, "0 line(s)") {
		t.Errorf("the zero Ref renders as %q; it must read as obviously empty rather than as a value", got)
	}
}

func TestLineCount(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{{"", 0}, {"a", 1}, {"a\n", 1}, {"a\nb", 2}, {"a\nb\n", 2}} {
		if got := Wrap(c.in).lines(); got != c.want {
			t.Errorf("lines(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}
