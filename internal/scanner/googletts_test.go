package scanner

import "testing"

func TestGooglettsUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from google.cloud import texttospeech
client = texttospeech.TextToSpeechClient()
audio = client.synthesize_speech(input=data, voice=voice, audio_config=config)
`})
	wantTiers(t, inv, map[string]string{"google-tts": TierCalled})
}

func TestGooglettsUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from google.cloud import storage
client = storage.Client()
`})
	wantTiers(t, inv, map[string]string{"google-tts": ""})
}

func TestGooglettsAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from google.cloud import texttospeech_v1
client = texttospeech_v1.TextToSpeechClient()
`})
	wantTiers(t, inv, map[string]string{"google-tts": TierCalled})
}
