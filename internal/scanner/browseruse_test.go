package scanner

import "testing"

func TestBrowserUseCloud(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"requirements.txt": "browser-use-sdk\n",
			"agent.py": `from browser_use_sdk.v4 import BrowserUse

with BrowserUse() as client:
    run = client.runs.create("Find the top 3 trending repos on GitHub today")
    result = client.runs.wait_for_completion(run.id)
    print(result.result)
`,
		}, TierCalled},
		{"node", map[string]string{
			"package.json": `{"dependencies":{"browser-use-sdk":"^3.16.0"}}`,
			"a.ts": `import { BrowserUse } from "browser-use-sdk/v4";

const client = new BrowserUse();
const run = await client.runs.create({
  task: "Find the top 3 trending repos on GitHub today",
});
`,
		}, TierCalled},
		{"direct API in the EU", map[string]string{
			"a.py": `import requests
r = requests.post("https://api.eu.browser-use.com/api/v3/sessions", json={"task": t}, headers=h)
`,
		}, TierCalled},
		{"open source library", map[string]string{
			"requirements.txt": "browser-use\n",
			"a.py": `from browser_use import Agent, Browser
agent = Agent(task="x", llm=llm)
`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"browser-use": tc.want})
		})
	}
}
