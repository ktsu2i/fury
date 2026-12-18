package config

import "testing"

func TestInitTemplateParses(t *testing.T) {
	c, err := Parse([]byte(InitTemplate))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Labels) != 1 || len(c.Views) != 1 {
		t.Errorf("unexpected template config: %+v", c)
	}
}
