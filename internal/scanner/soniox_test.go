package scanner

import "testing"

func TestSoniox(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"requirements.txt": "soniox\n",
			"transcribe.py": `from soniox import SonioxClient

client = SonioxClient()
transcript = client.stt.transcribe_and_wait_with_tokens(
    file="path/to/audio.mp3",
    delete_after=True,
)
print(transcript.text)
client.close()
`,
		}, TierCalled},
		{"node", map[string]string{
			"package.json": `{"dependencies":{"@soniox/node":"^2.7.1"}}`,
			"a.ts": `import { SonioxNodeClient } from '@soniox/node';

const client = new SonioxNodeClient();
const audio = await client.tts.generate({ text: 'Hello', voice: 'Adrian', language: 'en' });
`,
		}, TierCalled},
		{"direct API", map[string]string{
			"a.py": `import requests
r = requests.post("https://api.soniox.com/v1/transcriptions", json={"model": "stt-async-v4", "audio_url": u}, headers=h)
`,
		}, TierCalled},
		{"direct API in the EU", map[string]string{
			"a.py": `import requests
r = requests.post("https://api.eu.soniox.com/v1/transcriptions", json={"model": "stt-async-v4", "audio_url": u}, headers=h)
`,
		}, TierCalled},
		{"link to the website", map[string]string{
			"a.py": `DOCS = "https://soniox.com/docs"`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"soniox": tc.want})
		})
	}
}
