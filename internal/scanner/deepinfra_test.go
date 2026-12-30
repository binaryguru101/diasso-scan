package scanner

import "testing"

func TestDeepinfraUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { TextGeneration } from "deepinfra";
const client = new TextGeneration(url, token);
await client.generate({ input: prompt });
`})
	wantTiers(t, inv, map[string]string{"deepinfra": TierCalled})
}

func TestDeepinfraUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { Embeddings } from "local-embeddings";
const client = new Embeddings(url, token);
`})
	wantTiers(t, inv, map[string]string{"deepinfra": ""})
}

func TestDeepinfraAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { Embeddings } from "deepinfra";
const client = new Embeddings(url, token);
`})
	wantTiers(t, inv, map[string]string{"deepinfra": TierCalled})
}
