package scanner

import "testing"

func TestSpeechmaticsUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from speechmatics.batch import AsyncClient
client = AsyncClient(api_key=key)
result = await client.transcribe("audio.wav")
`})
	wantTiers(t, inv, map[string]string{"speechmatics": TierCalled})
}

func TestSpeechmaticsUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from example import AsyncClient
client = AsyncClient(api_key=key)
`})
	wantTiers(t, inv, map[string]string{"speechmatics": ""})
}

func TestSpeechmaticsAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from speechmatics.rt import AsyncClient
client = AsyncClient(api_key=key)
`})
	wantTiers(t, inv, map[string]string{"speechmatics": TierCalled})
}
