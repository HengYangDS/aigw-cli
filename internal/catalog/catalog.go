package catalog

import "72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/manifest"

const teamProfiles = `version = 1
recommended_default = "gpt-5.6-sol-cdx"

[accounts.dmx]
label = "DMXAPI"

[accounts.dmx.endpoints]
openai_responses = "https://www.dmxapi.cn/v1"
anthropic = "https://www.dmxapi.cn"

[accounts.dmx.account_probe]
kind = "dmxapi"
base_url = "https://www.dmxapi.cn"

[profiles."gpt-5.6-sol-cdx"]
label = "GPT-5.6 Sol Codex"
account = "dmx"
client = "codex"

[profiles."gpt-5.6-sol-cdx".models]
codex = "gpt-5.6-sol-cdx"

[profiles."gpt-5.6-terra-cdx"]
label = "GPT-5.6 Terra Codex"
account = "dmx"
client = "codex"

[profiles."gpt-5.6-terra-cdx".models]
codex = "gpt-5.6-terra-cdx"

[profiles."gpt-5.6-luna-cdx"]
label = "GPT-5.6 Luna Codex"
account = "dmx"
client = "codex"

[profiles."gpt-5.6-luna-cdx".models]
codex = "gpt-5.6-luna-cdx"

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

[profiles."claude-fable-5"]
label = "Claude Fable 5"
account = "dmx"
client = "claude"

[profiles."claude-fable-5".models]
claude = "claude-fable-5"

[profiles."claude-fable-5-ssvip"]
label = "Claude Fable 5 SSVIP"
account = "dmx"
client = "claude"

[profiles."claude-fable-5-ssvip".models]
claude = "claude-fable-5-ssvip"

[profiles."claude-sonnet-5"]
label = "Claude Sonnet 5"
account = "dmx"
client = "claude"

[profiles."claude-sonnet-5".models]
claude = "claude-sonnet-5"

[profiles."claude-sonnet-5-ssvip"]
label = "Claude Sonnet 5 SSVIP"
account = "dmx"
client = "claude"

[profiles."claude-sonnet-5-ssvip".models]
claude = "claude-sonnet-5-ssvip"

[profiles."claude-opus-4-8-thinking"]
label = "Claude Opus 4.8 Thinking"
account = "dmx"
client = "claude"

[profiles."claude-opus-4-8-thinking".models]
claude = "claude-opus-4-8-thinking"

[profiles."claude-opus-4-8-ssvip"]
label = "Claude Opus 4.8 SSVIP"
account = "dmx"
client = "claude"

[profiles."claude-opus-4-8-ssvip".models]
claude = "claude-opus-4-8-ssvip"
`

func Team() (manifest.Manifest, error) { return manifest.Parse([]byte(teamProfiles)) }
