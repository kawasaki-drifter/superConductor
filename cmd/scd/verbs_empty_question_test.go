package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// call drives one handler and reports BOTH what it answered and whether it reached the pipeline.
//
// THE ENGINE IS A ZERO verbEngine ON PURPOSE, and the panic that causes is the oracle rather than an
// accident to be tolerated: a zero engine has a nil router, so ANY request that gets past the guard dies in
// router.Serve. "Reached the pipeline" is therefore observable, and the property under test — that a body
// carrying no question is refused BEFORE the pipeline — has a direct witness instead of being inferred from
// a status code alone. Recovering here (rather than letting it abort the run) is what lets a missing guard
// fail with this file's own sentence instead of a segfault trace, and lets the control arm below assert the
// OPPOSITE reach on the same instrument.
func call(t *testing.T, h func(http.ResponseWriter, *http.Request), path, body string) (code int, reachedPipeline bool) {
	t.Helper()
	defer func() {
		if recover() != nil {
			reachedPipeline = true
		}
	}()
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return w.Code, false
}

// A REQUEST CARRYING NO QUESTION IS NOT AN UNANSWERABLE QUESTION. docs/07 §3 forbids a 4xx for an answer
// with nothing to cite — a question this appliance WAS asked and could not ground. It says nothing about a
// body that never carried one, and conflating the two is what produced the defect: nothing was asked, so
// there is no answer to class, and entering one in the record is the fabrication the class system exists to
// prevent.
//
// THE FIRST CASE IS THE ONE MEASURED IN THE WILD. encoding/json ignores unknown fields, so
// {"verb":"ask","body":"..."} — the shape TASKS.md itself documented — decodes to Question=="" and returned
// 200 with a confident answer of record denying facts the corpus states, appended to the append-only record
// because this verb sits behind recordBacked. It is listed FIRST because a caller actually sent it.
func TestAskRefusesARequestCarryingNoQuestion(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"wrong field names (the measured case)", `{"verb":"ask","body":"Where does the water come from?"}`},
		{"explicitly empty", `{"question":""}`},
		{"whitespace only", `{"question":"   \n\t "}`},
		{"absent field", `{"voice":true}`},
		{"empty object", `{}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, reached := call(t, (&server{verbs: &verbEngine{}}).handleAsk, "/v1/ask", c.body)
			if reached {
				t.Fatalf("no question was asked and the request REACHED THE PIPELINE — this is the shape that "+
					"was answered 200 and written to the record\n  body sent: %s", c.body)
			}
			if code != http.StatusBadRequest {
				t.Errorf("no question was asked, yet the appliance answered: got HTTP %d, want %d\n  body sent: %s",
					code, http.StatusBadRequest, c.body)
			}
		})
	}
}

func TestReportRefusesARequestCarryingNoRequest(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"wrong field name", `{"question":"draft me a report"}`},
		{"explicitly empty", `{"request":""}`},
		{"whitespace only", `{"request":"  "}`},
		{"empty object", `{}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, reached := call(t, (&server{verbs: &verbEngine{}}).handleReport, "/v1/report", c.body)
			if reached {
				t.Fatalf("no report was requested and the request REACHED THE PIPELINE\n  body sent: %s", c.body)
			}
			if code != http.StatusBadRequest {
				t.Errorf("no report was requested, yet the appliance drafted one: got HTTP %d, want %d\n  body sent: %s",
					code, http.StatusBadRequest, c.body)
			}
		})
	}
}

// THE CONTROL, and it is what stops the refusal above from being satisfied by "refuse everything" — the
// degenerate this whole class of guard falls into. A well-formed question MUST get past the guard, and on
// the zero engine getting past it means reaching the nil router. So the pass condition here is the exact
// opposite reach the arms above forbid, measured on the same instrument rather than asserted.
func TestAWellFormedQuestionReachesThePipeline(t *testing.T) {
	code, reached := call(t, (&server{verbs: &verbEngine{}}).handleAsk, "/v1/ask",
		`{"question":"Where does the water come from?"}`)
	if !reached {
		t.Fatalf("a well-formed question did NOT reach the pipeline — the guard is refusing valid input "+
			"(HTTP %d)", code)
	}
}
