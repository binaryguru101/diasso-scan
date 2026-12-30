package scanner

import "testing"

func TestDigitaloceaninferenceUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from pydo.inference import Client
client = Client(token=token)
stream = client.chat.completions.create(model="sample", messages=messages)
`})
	wantTiers(t, inv, map[string]string{"digitalocean-inference": TierCalled})
}

func TestDigitaloceaninferenceUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from pydo import Client
client = Client(token=token)
client.droplets.list()
`})
	wantTiers(t, inv, map[string]string{"digitalocean-inference": ""})
}
