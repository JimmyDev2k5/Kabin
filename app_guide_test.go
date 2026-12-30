package main

import (
	"strings"
	"testing"
)

func TestGuideRequiresEvidenceAndBoundedGeometry(t *testing.T) {
	const ok = `{"state":"next","title":"Click","detail":"Choose New","expected":"Dialog opens","kind":"click","box":[0,5,234,65]}`
	for _, s := range []string{ok, "```json\n" + ok + "\n```", strings.Replace(ok, "next", "retry", 1)} {
		v, e := parseGuideStep(s)
		if e != nil || v["box"].([]int)[2] != 234 {
			t.Fatal(v, e)
		}
	}
	for _, bad := range []string{"[]", "[0,0,3]", "[-1,1,2,3]", "[5,0,5,20]", "[7,4,10,3]", "[0,1,1001,9]", "[0,0,990,900]", "[1,2,3,4,5]", "[0.3,1,5,6]"} {
		if _, err := parseGuideStep(strings.Replace(ok, "[0,5,234,65]", bad, 1)); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{"not json", ok + ok, strings.Replace(ok, "next", "auto", 1), strings.Replace(ok, "Dialog opens", "", 1), strings.Replace(ok, "click", "execute", 1)} {
		if _, err := parseGuideStep(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, state := range []string{"done", "blocked"} {
		v, err := parseGuideStep(strings.Replace(ok, "next", state, 1))
		if err != nil || v["box"] != nil {
			t.Fatal(state, v, err)
		}
	}
}
