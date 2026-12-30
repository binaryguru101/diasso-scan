package scanner

import "testing"

func TestOpenRouterClientImports(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from openrouter import OpenRouter
client = OpenRouter(api_key=key)
client.responses.send(model=model,input=prompt)
`})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app.ts": `import { OpenRouter } from "@openrouter/sdk";
const client = new OpenRouter({apiKey: token});
await client.responses.send({responsesRequest: request});
`})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
	inv, _ = scanTree(t, map[string]string{"main.go": `package main
import openrouter "github.com/OpenRouterTeam/go-sdk"
func main(){
 s := openrouter.New()
 s.Chat.Send(ctx, request)
}
`})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app.ts": `import { OpenRouter } from "./routing";
const router = new OpenRouter();
`})
	wantTiers(t, inv, map[string]string{"openrouter": ""})
}
