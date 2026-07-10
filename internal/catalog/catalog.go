package catalog

import "72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/manifest"

const teamProfiles = `version = 1
recommended_default = "gpt-5.6"

[accounts.dmx]
label = "DMXAPI"

[accounts.dmx.endpoints]
openai_responses = "https://www.dmxapi.cn/v1"
anthropic = "https://www.dmxapi.cn"

[accounts.dmx.account_probe]
kind = "dmxapi"
base_url = "https://www.dmxapi.cn"

[profiles."gpt-5.6"]
label = "GPT-5.6"
account = "dmx"
client = "codex"

[profiles."gpt-5.6".models]
codex = "gpt-5.6"

[profiles."gpt-5.5"]
label = "GPT-5.5"
account = "dmx"
client = "codex"

[profiles."gpt-5.5".models]
codex = "gpt-5.5"

[profiles."gpt-5.5-ssvip"]
label = "GPT-5.5 SSVIP"
account = "dmx"
client = "codex"

[profiles."gpt-5.5-ssvip".models]
codex = "gpt-5.5-ssvip"

[profiles."claude-sonnet"]
label = "Claude Sonnet"
account = "dmx"
client = "claude"

[profiles."claude-sonnet".models]
claude = "claude-sonnet"

[profiles."claude-opus"]
label = "Claude Opus"
account = "dmx"
client = "claude"

[profiles."claude-opus".models]
claude = "claude-opus"

[profiles."claude-fable"]
label = "Claude Fable"
account = "dmx"
client = "claude"

[profiles."claude-fable".models]
claude = "claude-fable"
`

func Team() (manifest.Manifest, error) { return manifest.Parse([]byte(teamProfiles)) }
