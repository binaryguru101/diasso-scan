package scanner

import "testing"

func TestAzuretranslatorUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `import requests
endpoint = "https://api.cognitive.microsofttranslator.com"
url = endpoint + "/translate"
response = requests.post(url, params=params, headers=headers, json=body)
`})
	wantTiers(t, inv, map[string]string{"azure-translator": TierCalled})
}

func TestAzuretranslatorUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `import requests
requests.get("https://example.cognitiveservices.azure.com/status")
`})
	wantTiers(t, inv, map[string]string{"azure-translator": ""})
}
