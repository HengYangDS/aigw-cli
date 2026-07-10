package catalog

import "72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/manifest"

const teamProfiles = `version = 1
recommended_default = "dmx"

[profiles.dmx]
label = "DMXAPI"

[profiles.dmx.endpoints]
openai_responses = "https://www.dmxapi.cn/v1"
anthropic = "https://www.dmxapi.cn"

[profiles.dmx.account_probe]
kind = "dmxapi"
base_url = "https://www.dmxapi.cn"
`

func Team() (manifest.Manifest, error) { return manifest.Parse([]byte(teamProfiles)) }
