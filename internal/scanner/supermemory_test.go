package scanner

import "testing"

func TestSupermemory(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"node", map[string]string{
			"package.json": `{"dependencies":{"supermemory":"^5.1.8"}}`,
			"memory.ts": `import { Supermemory } from "supermemory";

const client = new Supermemory({
  apiKey: process.env["SUPERMEMORY_API_KEY"], // the default; can be omitted
});

// Remember something about a user.
await client.add("user_alex", { content: "Alex prefers morning meetings.", id: "pref-1", dreaming: "instant" });

// Recall it later.
const { results } = await client.search("user_alex", { query: "when does alex like to meet?", limit: 5 });
`,
		}, TierCalled},
		{"python", map[string]string{
			"requirements.txt": "supermemory\n",
			"a.py": `from supermemory import Supermemory

client = Supermemory()
client.add("user_alex", content="Alex prefers morning meetings.", id="pref-1")
`,
		}, TierCalled},
		{"other package", map[string]string{
			"package.json": `{"dependencies":{"supermemory-other":"^1.0.0"}}`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"supermemory": tc.want})
		})
	}
}
