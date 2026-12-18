package cli_test

import "testing"

func TestActor(t *testing.T) {
	runCases(t, []cliCase{
		{name: "actor fallback", args: []string{"task", "append", "TASK-1", "n", "--json"}, out: `"author": "human"`,
			env: map[string]string{"FURY_ACTOR": "", "USER": ""}},
	})
}
