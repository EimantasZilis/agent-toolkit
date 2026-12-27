package skills

import "testing"

func TestSkillDetailsExplainDependencies(t *testing.T) {
	c := Catalog{{Name: "ticket-to-plan", Helpers: []string{"plan-review"}}}
	roles := map[string]string{"ticket-to-plan": "requested", "plan-review": "required"}
	for _, state := range []string{"selected", "installed"} {
		var observed []string
		if state == "installed" {
			observed = []string{"ticket-to-plan"}
		}
		want := "Required by the " + state + " ticket-to-plan skill"
		if got := c.Details("plan-review", roles, observed); got != want {
			t.Fatalf("details = %q, want %q", got, want)
		}
	}
	delete(roles, "ticket-to-plan")
	roles["plan-review"] = "retained"
	if got := c.Details("plan-review", roles, nil); got != "Previously installed; kept until explicitly removed" {
		t.Fatalf("retained helper explanation = %q", got)
	}
	roles["concise-output"] = "automatic"
	if got := c.Details("concise-output", roles, nil); got != "Included by Concise replies in Global settings" {
		t.Fatalf("automatic helper explanation = %q", got)
	}
}
