package ci

import (
	"list"
	"strings"
)

// pipeline.cue owns CI topology. Forge files are generated projections.

#OperatingSystem: "darwin" | "linux"
#JobID:           "accepted-ref-parity" | "quality" | "native-darwin" | "native-linux" | "selection-matrix-darwin" | "linux-secret-service" | "release-version" | "release-assets"
#Claim:           "accepted-ref-parity" | "source-quality" | "go-source-compatibility" | "native-product-journey" | "lifecycle-acceptance" | "selection-matrix" | "linux-secret-service" | "release-metadata" | "artifact-verification"

#Job: {
	name:   string
	stage:  "verify" | "release"
	rank:   int & >=0
	needs:  [...#JobID]
	claims: [#Claim, ...#Claim]
}

// Go's module and checksum hosts reset HTTP/2 streams during cold installs.
// Keep this transport choice in the installer process, not product execution.
installationEnvironment: GODEBUG: "http2client=0"

// Native startup ignores one explicit external tier; project discovery stays native.
// A project settings file cannot exclude globals already read during startup.
#MiseConfigurationEnvironment: {
	_root:                     string
	MISE_CONFIG_DIR:           "\(_root)/.config/mise/external"
	MISE_GLOBAL_CONFIG_FILE:   "\(_root)/.config/mise/external/config.toml"
	MISE_SYSTEM_CONFIG_DIR:    "\(_root)/.config/mise/external"
	MISE_IGNORED_CONFIG_PATHS: "\(_root)/.config/mise/external"
	...
}

// Git in every CI job names a new repository's first branch main.
gitEnvironment: {
	GIT_CONFIG_COUNT:   "1"
	GIT_CONFIG_KEY_0:   "init.defaultBranch"
	GIT_CONFIG_VALUE_0: "main"
}

linuxApt: {
	deadline: "timeout --verbose --kill-after=5s 240s"
	options:  "-o Acquire::Retries=1 -o Acquire::http::Timeout=30 -o Acquire::https::Timeout=30"
	update:   "\(deadline) apt-get \(options) update"
	install:  "\(deadline) apt-get \(options) install --no-install-recommends -y"
}

linuxToolchain: {
	// The runnable Mise image is intentionally small. Declare the complete
	// repository execution closure here so every Linux job inherits one owner.
	runtimePackages: ["libatomic1", "openssh-client", "procps", "time"]
	prepare:         "set -eu\n\(linuxApt.update)\nDEBIAN_FRONTEND=noninteractive \(linuxApt.install) \(strings.Join(runtimePackages, " "))"
	// Native source qualification links with cgo; artifact journeys skip it.
	compilerPackages: ["gcc", "libc6-dev"]
}

linuxSecretService: {
	packages: "dbus-x11 gnome-keyring libglib2.0-bin"
	session: {
		command: string
		// A private session isolates native state without changing vendor diagnostics.
		run: #"""
			dbus-run-session -- bash -s -euo pipefail -- "$@" <<'AIGW_SECRET_SERVICE'
			gdbus call --session --dest org.freedesktop.secrets --object-path /org/freedesktop/secrets --method org.freedesktop.Secret.Service.ReadAlias session | grep -Fq /org/freedesktop/secrets/collection/session
			gdbus call --session --dest org.freedesktop.secrets --object-path /org/freedesktop/secrets --method org.freedesktop.Secret.Service.SetAlias default /org/freedesktop/secrets/collection/session >/dev/null
			AIGW_VERIFY_SYSTEM_KEYRING=1 \#(command)
			AIGW_SECRET_SERVICE
			"""#
	}
	journey:       (session & {command: "mise exec --locked -- go test ./tools/release -run \"^TestNativeProductJourney/system_credential_store$\" -count=1 -v"}).run
	githubPrepare: "sudo -n \(linuxApt.update)\nsudo -n DEBIAN_FRONTEND=noninteractive \(linuxApt.install) \(packages)"
	github:        "\(githubPrepare)\n\(journey)"
}

// Codex's Linux sandbox runs commands through bubblewrap. On the Ubuntu 24.04
// runner the distribution's bwrap needs that release's AppArmor profile, as
// OpenAI's sandbox prerequisites state; the runner's user-namespace restriction
// stays in force for everything else.
linuxClientSandbox: {
	packages: "bubblewrap apparmor-profiles apparmor-utils"
	profile:  "bwrap-userns-restrict"
	github:   "set -eu\nsudo -n \(linuxApt.update)\nsudo -n DEBIAN_FRONTEND=noninteractive \(linuxApt.install) \(packages)\nsudo -n install -m 0644 /usr/share/apparmor/extra-profiles/\(profile) /etc/apparmor.d/\(profile)\nsudo -n apparmor_parser -r /etc/apparmor.d/\(profile)"
}

commands: {
	install:      "env GODEBUG=\(installationEnvironment.GODEBUG) mise install --locked"
	bootstrap:    "mise run bootstrap"
	resolveLocks: "mise run dependencies:resolve"
	quality:      "mise exec --locked -- go run ./tools/ci quality"
	source:       "mise exec --locked -- go run ./tools/ci source"
	native: {
		for platform in productEvidence.native {
			(platform): "mise exec --locked -- go run ./tools/ci native --platform \(platform)"
		}
	}
	// The quality graph owns the gate's command; a matrix job runs it by name.
	selectionMatrix:   "mise exec --locked -- go run ./tools/ci gate selection-matrix"
	version:           "mise exec --locked -- go run ./tools/release validate-version-tag"
	artifacts:         "mise exec --locked -- go run ./tools/release verify-artifacts build/artifacts/published"
	acceptedRefParity: "mise exec --locked -- go run ./tools/forge refs --remote \(lifecycle.checkoutRemote) --expect \"\(lifecycle.releaseBranch)=${{ github.sha }}\" --expect \"\(lifecycle.acceptedBranch)=${{ github.sha }}\""
}

toolchainTools: {
	bootstrap:   ["go", "node", "npm"]
	performance: ["github:sharkdp/hyperfine"]
	portableQuality: list.Concat([bootstrap, [
		"cue",
		"github:boyter/scc",
		"github:editorconfig-checker/editorconfig-checker",
		"github:gitleaks/gitleaks",
		"github:golangci/golangci-lint",
		"github:goreleaser/goreleaser",
		"github:google/osv-scanner",
		"github:rhysd/actionlint",
	], performance, [
		"shellcheck",
		"taplo",
		"typos",
		// ETHOS's format ownership runs the quality graph's format gate.
		"github:HengYangDS/ethos",
	]])
	links:   ["github:lycheeverse/lychee"]
	quality: list.Concat([portableQuality, links])
	// Native jobs run the portable quality tools beside syft and gh.
	native: list.Concat([quality, ["github:anchore/syft", "gh"]])
	// An artifact-only journey prepares only its own Forge's CLI.
	nativeArtifact:     ["go", "gh", "github:goreleaser/goreleaser"]
	nativeClientSupply: ["node"]
	secretService:      ["go", "github:goreleaser/goreleaser"]
	darwin:             ["github:indygreg/apple-platform-rs"]
}

goToolchain: MISE_ENABLE_TOOLS:      "go"
qualityToolchain: MISE_ENABLE_TOOLS: strings.Join(toolchainTools.quality, ",")
nativeToolchain: {
	for platform in productEvidence.native {
		(platform): MISE_ENABLE_TOOLS: strings.Join(list.Concat([
			toolchainTools.native,
			if platform == "darwin" {toolchainTools.darwin},
			if platform != "darwin" {[]},
		]), ",")
	}
}

nativeArtifactToolchain: {
	for platform in productEvidence.native {
		(platform): MISE_ENABLE_TOOLS: strings.Join(list.Concat([
			toolchainTools.nativeArtifact,
			if platform == "darwin" {toolchainTools.darwin},
			if platform != "darwin" {[]},
		]), ",")
	}
}

// This projection binds the shared governed roles; no repository declaration
// can introduce another branch policy.
branch_roles: {accepted_branch: "dev", release_branch: "main"}

lifecycle: {
	releaseBranch:  branch_roles.release_branch
	acceptedBranch: branch_roles.accepted_branch
	checkoutRemote: "origin"
}

// Product evidence is declared once; each Forge projects the complete matrix.
productEvidence: native: ["darwin", "linux"]

// Both Forges' quality jobs run the whole quality graph on this platform's
// runners; their toolchain setup is written for Linux.
qualityPlatform: #OperatingSystem & "linux"

// Every other native platform runs the quality graph's selection-matrix gate
// in a job of its own, beside that platform's native job. Its jobs are written
// for the macOS runner host, not for a Linux container.
matrixPlatforms: [for platform in productEvidence.native if platform != qualityPlatform {platform & "darwin"}]

// The matrix jobs, named after their platforms.
matrixJobs: [for platform in matrixPlatforms {"selection-matrix-\(platform)"}]

// The selection matrix's own bound in whole minutes. tools/ci/projection
// derives it from the matrix's slowest measured run (SelectionMatrixBound), the
// quality graph runs the matrix within it, and `ci project` supplies it here.
selectionMatrixBoundMinutes: int & >0

// The longest measured work that can precede the selection matrix in one
// GitHub job, a quality job or a full-quality native run: the macOS run step
// and the setup before it, counted as if all of it ran first. The design of
// drop-windows-and-intel-macos (D5) gives the runs.
selectionMatrixPrecedingWork: {
	runStepSeconds: 976
	setupSeconds:   120
}

// The budget of every GitHub job that can run the selection matrix, the
// quality job, each native job and each matrix job: the preceding work and the
// matrix's bound, rounded up to whole ten minutes, so a slower measured run
// raises it.
matrixJobMinutes: div(selectionMatrixPrecedingWork.runStepSeconds+selectionMatrixPrecedingWork.setupSeconds+selectionMatrixBoundMinutes*60+599, 600) * 10

// This map owns native execution evidence only. Product release targets remain
// solely owned by .config/release/goreleaser/.goreleaser.yaml.
nativeEvidence: {
	darwin: {
		name: "macOS"
		// The declared Forge names its ARM64 macOS runner with this one label.
		_runner: "macos-latest"
		github: runner: _runner
	}
	linux: {
		name: "Linux"
		github: runner: "ubuntu-24.04"
	}
}

graph: {
	[#JobID]:              #Job
	"accepted-ref-parity": {name: "Accepted ref parity", stage: "verify", rank: 0, needs: [], claims: ["accepted-ref-parity"]}
	quality:               {name: "Quality and governance", stage: "verify", rank: 0, needs: [], claims: ["source-quality"]}
	for platform in productEvidence.native {
		"native-\(platform)": {name: "Native \(nativeEvidence[platform].name) acceptance", stage: "verify", rank: 0, needs: [], claims: ["go-source-compatibility", "native-product-journey", "lifecycle-acceptance"]}
	}
	for platform in matrixPlatforms {
		"selection-matrix-\(platform)": {name: "\(nativeEvidence[platform].name) selection matrix", stage: "verify", rank: 0, needs: [], claims: ["selection-matrix"]}
	}
	"linux-secret-service": {name: "Linux Secret Service", stage: "verify", rank: 0, needs: [], claims: ["linux-secret-service"]}
	"release-version":      {name: "Release version", stage: "verify", rank: 0, needs: [], claims: ["release-metadata"]}
	"release-assets":       {name: "Verify published release artifacts", stage: "release", rank: 1, needs: list.Concat([["quality"], [for platform in productEvidence.native {"native-\(platform)"}], matrixJobs, ["linux-secret-service", "release-version"]]), claims: ["artifact-verification"]}
}

// The same declared release dependencies name the GitHub tag jobs; the
// read-only Release workflow must not substitute another peer or attempt.
githubTagEvidenceJobs: strings.Join([
	for dependency in graph["release-assets"].needs {
		"--job '\(graph[dependency].name)'"
	},
], " ")

githubFullVerificationCondition:   "github.ref_type == 'tag' || github.event_name == 'pull_request' || github.event_name == 'workflow_dispatch' || (github.event_name == 'push' && (github.ref_name == '\(lifecycle.acceptedBranch)' || github.ref_name == '\(lifecycle.releaseBranch)'))"
githubSourceVerificationCondition: "(\(githubFullVerificationCondition)) && (github.event_name != 'workflow_dispatch' || github.ref_type == 'tag' || inputs.full_quality || inputs.refresh_locks || inputs.native_clients || inputs.candidate_tag == '')"

githubCommitBase: "${{ inputs.commit_base || github.event.pull_request.base.sha || (github.ref_type == 'tag' && format('{0}^', github.sha)) || github.event.before || format('{0}^', github.sha) }}"

_graphOrder: {
	for id, job in graph {
		for dependency in job.needs {
			"\(id) after \(dependency)": graph[dependency].rank < job.rank
		}
	}
}

// The Mise release every job installs; the GitHub setup action's version input.
miseVersion: "2026.12.7"

// Official native clients for real-client acceptance, pinned once. Each GitHub
// native job installs the clients its host declares.
nativeClients: {
	codex:  "0.177.4"
	claude: "2.1.346"
	// The Hermes release commit with its tag, and the SHA-256 of that
	// release's scripts/install.sh.
	hermes: {
		commit:    "0d1146454c1f98757ec420f14ab480c29dc8367e" // v1.0.3
		installer: "834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39"
	}
}

actions: {
	checkout: "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1"        // v7.0.1
	mise:     "jdx/mise-action@138657d3802327733c2c415677eb495ff96a46ca"         // v5.6.0
	upload:   "actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9" // v7.0.2
}

dependencyEvidencePath: "build/verification/dependencies"
workflowEvidencePath:   "build/verification/workflows"

// Every artifact that a job retains expires after this many days.
evidenceRetentionDays: 7

#DependencyEvidenceGitHubStep: {
	_name: string
	name:  "Retain native dependency evidence"
	if:    "always()"
	uses:  actions.upload
	with: {
		name:                _name
		path:                dependencyEvidencePath
		"if-no-files-found": "ignore"
		"retention-days":    evidenceRetentionDays
	}
}

#SourceCheckout: {
	name: "Check out the exact product commit"
	uses: actions.checkout
	with: {
		ref:           "${{ github.event.pull_request.head.sha || github.sha }}"
		"fetch-depth": 0
	}
}

#Toolchain: {
	name: "Install the locked toolchain"
	uses: actions.mise
	env:  installationEnvironment
	with: {
		version:          miseVersion
		install:          true
		install_args:     "--locked"
		cache:            true
		cache_key_prefix: "mise-${{ github.job }}"
	}
}

#SourceEvidenceGitHubStep: {
	_name: string
	name:  "Retain native source evidence"
	if:    "always()"
	uses:  actions.upload
	with:  {name: _name, path: "\(workflowEvidencePath)\nbuild/verification/coverage", "if-no-files-found": "ignore", "retention-days": evidenceRetentionDays}
}

// A manual run selects its native platforms, from a tag ref too.
githubNativePlatformCondition: {
	for platform in productEvidence.native {
		(platform): "(\(githubFullVerificationCondition)) && (github.event_name != 'workflow_dispatch' || inputs.native_platform == '' || inputs.native_platform == 'all' || inputs.native_platform == '\(platform)')"
	}
}

// A native platform's source run: every run but a manual one that qualifies
// every quality tool, which runs the whole quality graph, or that accepts a
// baseline or candidate tag.
githubNativeSourceRun: "github.event_name != 'workflow_dispatch' || (!inputs.full_quality && inputs.baseline_tag == '' && inputs.candidate_tag == '')"

// The selection tests of a platform without a quality job, beside its native
// job and in that job's source runs.
#MatrixGitHubJob: {
	_platform:         #OperatingSystem
	name:              "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph["selection-matrix-\(_platform)"].name)' || '\(graph["selection-matrix-\(_platform)"].name)' }}"
	"runs-on":         nativeEvidence[_platform].github.runner
	"timeout-minutes": matrixJobMinutes
	if:                "(\(githubNativePlatformCondition[_platform])) && (\(githubNativeSourceRun))"
	env:               goToolchain
	steps: [
		#SourceCheckout,
		#Toolchain,
		{name: "Run the selection tests on \(nativeEvidence[_platform].name)", run: commands.selectionMatrix},
	]
}

#NativeGitHubJob: {
	_platform:            #OperatingSystem
	_sourceCondition:     "github.event_name != 'workflow_dispatch' || inputs.full_quality || inputs.refresh_locks || inputs.native_clients || inputs.candidate_tag == ''"
	_historicalCondition: "github.event_name == 'workflow_dispatch' && (inputs.baseline_tag != '' || inputs.candidate_tag != '' || inputs.native_clients || inputs.diagnostic_client != '' || inputs.macos_keychain || inputs.performance || inputs.performance_attribution)"
	// Real clients are supplied for the retained-predecessor journey of the
	// job's own host; every outcome retires the supply.
	_clientSelection:     "github.event_name == 'workflow_dispatch' && inputs.native_clients && inputs.baseline_tag != ''"
	_clients:             "${{ inputs.native_clients && inputs.diagnostic_client == '' }}"
	_clientTools:         "${{ inputs.native_clients && ',\(strings.Join(toolchainTools.nativeClientSupply, ","))' || '' }}"
	_hermesArguments:     " --hermes-commit \(nativeClients.hermes.commit) --hermes-installer-sha256 \(nativeClients.hermes.installer)"
	_historicalArguments: "--peer=github --repository=\"$GITHUB_REPOSITORY\" --baseline-tag=\"$AIGW_BASELINE_TAG\" --tag=\"$AIGW_CANDIDATE_TAG\" --clients=\(_clients) --diagnostic-client=\"$AIGW_NATIVE_DIAGNOSTIC_CLIENT\" --performance-attribution=${{ inputs.performance_attribution }}"
	_performanceCommand:  "mise run performance \(_historicalArguments) --performance \"$GITHUB_WORKSPACE/build/performance\""
	_historicalEnvironment: _credentialEnvironment & {
		if _platform == "darwin" {
			AIGW_VERIFY_SYSTEM_KEYRING: "${{ github.event_name == 'workflow_dispatch' && inputs.macos_keychain && '1' || '0' }}"
		}
		GH_TOKEN:                      "${{ github.token }}"
		GH_PROMPT_DISABLED:            "1"
		AIGW_BASELINE_TAG:             "${{ inputs.baseline_tag }}"
		AIGW_CANDIDATE_TAG:            "${{ inputs.candidate_tag }}"
		AIGW_NATIVE_DIAGNOSTIC_CLIENT: "${{ inputs.diagnostic_client }}"
		AIGW_RELEASE_ARTIFACT_SIGNER:  "${{ vars.AIGW_RELEASE_ARTIFACT_SIGNER }}"
	}
	_credentialEnvironment: {
		if _platform == "darwin" {
			AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE: "ephemeral-host"
		}
	}
	name:      "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph["native-\(_platform)"].name)' || '\(graph["native-\(_platform)"].name)' }}"
	"runs-on": nativeEvidence[_platform].github.runner

	"timeout-minutes": matrixJobMinutes
	if:                githubNativePlatformCondition[_platform]
	env: MISE_ENABLE_TOOLS: "${{ (\(_sourceCondition)) && '\(nativeToolchain[_platform].MISE_ENABLE_TOOLS)' || inputs.performance && '\(nativeArtifactToolchain[_platform].MISE_ENABLE_TOOLS),\(strings.Join(toolchainTools.performance, ","))' || '\(nativeArtifactToolchain[_platform].MISE_ENABLE_TOOLS)' }}\(_clientTools)"
	steps: [
		#SourceCheckout,
		#Toolchain,
		{name: "Prepare locked dependencies", if: _sourceCondition, run: commands.bootstrap},
		if _platform == "linux" {
			name: "Prepare native Secret Service"
			if:   "\(_sourceCondition) || \(_historicalCondition)"
			run:  linuxSecretService.githubPrepare
		},
		if _platform == "linux" {
			name: "Prepare native memory measurement"
			if:   "\(_sourceCondition) || inputs.performance"
			run:  "set -eu\nsudo -n \(linuxApt.update)\nsudo -n DEBIAN_FRONTEND=noninteractive \(linuxApt.install) time"
		},
		{
			name: "Verify native lock resolution"
			if:   "github.event_name == 'workflow_dispatch' && inputs.refresh_locks"
			env: MISE_GITHUB_TOKEN: "${{ github.token }}"
			run: commands.resolveLocks
		},
		{
			name: "Retain native lock observation"
			if:   "always() && github.event_name == 'workflow_dispatch' && inputs.refresh_locks"
			uses: actions.upload
			with: {
				name:                   "mise-lock-\(_platform)"
				path:                   ".config/mise/mise.lock\n.config/mise/locks\n"
				"include-hidden-files": true
				"retention-days":       evidenceRetentionDays
			}
		},
		for full in [false, true] {
			if !full {
				name: "Run native \(nativeEvidence[_platform].name) acceptance"
				if:   githubNativeSourceRun
				run:  commands.native[_platform]
			}
			if full {
				name: "Qualify all repository tools on \(nativeEvidence[_platform].name)"
				if:   "github.event_name == 'workflow_dispatch' && inputs.full_quality"
				run:  "\(commands.native[_platform]) --full-quality"
			}
			if full || _platform != "linux" {
				env: _credentialEnvironment & {
					if full {CGO_ENABLED: "1"}
				}
			}
		},
		if _platform == "linux" {
			name: "Prepare the Linux client sandbox"
			if:   _clientSelection
			run:  linuxClientSandbox.github
		},
		{
			name:              "Prepare official native clients"
			if:                _clientSelection
			"timeout-minutes": 20
			env: {
				GH_TOKEN:            ""
				GITHUB_TOKEN:        ""
				GIT_TERMINAL_PROMPT: "0"
			}
			run: "mise exec --locked -- go run ./tools/ci native-clients supply --root \"$RUNNER_TEMP\" --github-env \"$GITHUB_ENV\" --codex \(nativeClients.codex) --claude \(nativeClients.claude)\(_hermesArguments)"
		},
		for trust in [{kind: "source", flag: ""}, {kind: "artifact", flag: " --artifact"}] {
			name: "Prepare native \(trust.kind) trust"
			if:   _historicalCondition
			env: {
				AIGW_RELEASE_ALLOWED_SIGNERS:          "${{ vars.AIGW_RELEASE_ALLOWED_SIGNERS }}"
				AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS: "${{ vars.AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS }}"
			}
			run: "mise exec --locked -- go run ./tools/ci trust-input\(trust.flag) --output \"$RUNNER_TEMP/aigw-native-\(trust.kind)-signers\" --github-env \"$GITHUB_ENV\""
		},
		{
			name: "Run historical release acceptance"
			if:   _historicalCondition + " && !inputs.performance"
			env:  _historicalEnvironment
			if _platform == "linux" {
				run: (linuxSecretService.session & {command: "mise exec --locked -- go run ./tools/release accept-native \(_historicalArguments)"}).run
			}
			if _platform != "linux" {
				run: "mise exec --locked -- go run ./tools/release accept-native \(_historicalArguments)"
			}
		},
		{
			name: "Measure historical release performance"
			if:   _historicalCondition + " && inputs.performance"
			env:  _historicalEnvironment
			if _platform == "linux" {
				run: (linuxSecretService.session & {command: _performanceCommand}).run
			}
			if _platform != "linux" {
				run: _performanceCommand
			}
		},
		{
			name: "Remove official native client supply"
			if:   "always() && \(_clientSelection)"
			run:  "mise exec --locked -- go run ./tools/ci native-clients retire"
		},
		#DependencyEvidenceGitHubStep & {_name: "dependency-evidence-\(_platform)"},
		#SourceEvidenceGitHubStep & {_name: "source-evidence-\(_platform)"},
		{
			name: "Retain native performance samples"
			if:   "always() && github.event_name == 'workflow_dispatch' && inputs.performance"
			uses: actions.upload
			with: {
				name:                "performance-\(_platform)"
				path:                "build/performance"
				"if-no-files-found": "error"
				"retention-days":    evidenceRetentionDays
			}
		},
	]
}

githubVerify: {
	name: "Verify"
	defaults: run: shell: "bash"
	env: gitEnvironment & (#MiseConfigurationEnvironment & {_root: "${{ github.workspace }}"})
	"on": {
		push: {branches: [lifecycle.acceptedBranch, lifecycle.releaseBranch], tags: ["v*"]}
		"pull_request": branches: [lifecycle.acceptedBranch, lifecycle.releaseBranch]
		"workflow_dispatch": inputs: {
			native_platform: {
				description: "Native platform to qualify; partial runs do not establish full release readiness"
				required:    false
				type:        "choice"
				default:     "all"
				options:     ["all", for platform in productEvidence.native {platform}]
			}
			full_quality: {
				description: "Qualify all repository quality tools on each native platform"
				required:    false
				type:        "boolean"
				default:     false
			}
			native_clients: {
				description: "With baseline_tag, qualify each selected host's real clients through the existing release lifecycle"
				required:    false
				type:        "boolean"
				default:     false
			}
			diagnostic_client: {
				description: "Diagnose one supplied native client with baseline/candidate inputs; not full acceptance"
				required:    false
				type:        "string"
				default:     ""
			}
			macos_keychain: {
				description: "With baseline_tag, qualify only the published predecessor Keychain journey on disposable macOS"
				required:    false
				type:        "boolean"
				default:     false
			}
			performance: {
				description: "Measure published candidate_tag against baseline_tag with retained native samples"
				required:    false
				type:        "boolean"
				default:     false
			}
			performance_attribution: {
				description: "With performance=true, diagnose components without qualifying performance budgets"
				required:    false
				type:        "boolean"
				default:     false
			}
			refresh_locks: {
				description: "Verify two native mise lock refreshes without changing committed inputs"
				required:    false
				type:        "boolean"
				default:     false
			}
			commit_base: {
				description: "Optional exclusive base; defaults to the selected commit's parent for manual diagnostics"
				required:    false
				type:        "string"
			}
			baseline_tag: {
				description: "Optional historical release tag for packaged upgrade and rollback acceptance"
				required:    false
				type:        "string"
			}
			candidate_tag: {
				description: "With baseline_tag, consume this published candidate without rebuilding"
				required:    false
				type:        "string"
			}
		}
	}
	permissions: contents: "read"
	concurrency: {
		group:                "verify-${{ github.workflow }}-${{ github.ref }}-${{ github.event_name == 'workflow_dispatch' && github.run_id || 'automatic' }}"
		"cancel-in-progress": true
	}
	jobs: {
		"accepted-ref-parity": {
			name:              "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph["accepted-ref-parity"].name)' || '\(graph["accepted-ref-parity"].name)' }}"
			"runs-on":         nativeEvidence.linux.github.runner
			"timeout-minutes": 5
			if:                "github.event_name == 'push' && github.ref_name == '\(lifecycle.releaseBranch)'"
			env:               goToolchain
			steps: [
				#SourceCheckout,
				#Toolchain,
				{name: "Verify main and dev name the same product object", run: commands.acceptedRefParity},
			]
		}
		quality: {
			name:              "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph.quality.name)' || '\(graph.quality.name)' }}"
			"runs-on":         nativeEvidence[qualityPlatform].github.runner
			"timeout-minutes": matrixJobMinutes
			if:                githubSourceVerificationCondition
			env:               qualityToolchain
			steps: [
				#SourceCheckout,
				#Toolchain,
				{
					name: "Prepare native memory measurement"
					run:  "set -eu\nsudo -n \(linuxApt.update)\nsudo -n DEBIAN_FRONTEND=noninteractive \(linuxApt.install) time"
				},
				{name: "Prepare locked dependencies", run: commands.bootstrap},
				{
					name: "Materialize provenance trust input"
					env: AIGW_RELEASE_ALLOWED_SIGNERS: "${{ vars.AIGW_RELEASE_ALLOWED_SIGNERS }}"
					run: "mise exec --locked -- go run ./tools/ci trust-input --output \"$RUNNER_TEMP/aigw-allowed-signers\" --github-env \"$GITHUB_ENV\""
				},
				{
					name: "Verify pushed release tag provenance"
					if:   "github.ref_type == 'tag'"
					env: SELECTED_TAG: "${{ github.ref_name }}"
					run: "mise exec --locked -- go run ./tools/forge tag --tag \"$SELECTED_TAG\" --allowed-signers \"$AIGW_RELEASE_ALLOWED_SIGNERS_FILE\""
				},
				{
					name: "Run quality and governance"
					env: {
						CGO_ENABLED:                       "0"
						AIGW_COMMIT_BASE:                  githubCommitBase
						AIGW_RELEASE_AUTHOR_EMAIL:         "${{ vars.AIGW_RELEASE_AUTHOR_EMAIL }}"
						AIGW_RELEASE_ALLOWED_SIGNERS_FILE: "${{ env.AIGW_RELEASE_ALLOWED_SIGNERS_FILE }}"
						AIGW_CHANGELOG_RELEASE_TAG:        "${{ github.ref_type == 'tag' && github.ref_name || '' }}"
					}
					run: commands.quality
				},
				#DependencyEvidenceGitHubStep & {_name: "dependency-evidence-quality"},
				#SourceEvidenceGitHubStep & {_name: "source-evidence-quality"},

			]
		}
		"linux-secret-service": {
			name:              "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph["linux-secret-service"].name)' || '\(graph["linux-secret-service"].name)' }}"
			"runs-on":         nativeEvidence.linux.github.runner
			"timeout-minutes": 25
			if:                githubSourceVerificationCondition
			env: {
				MISE_ENABLE_TOOLS: strings.Join(toolchainTools.secretService, ",")
				CGO_ENABLED:       "0"
			}
			steps: [
				#SourceCheckout,
				#Toolchain,
				{name: "Qualify Linux Secret Service", run: linuxSecretService.github},
			]
		}
		"release-version": {
			name:              "${{ github.event_name == 'workflow_dispatch' && 'Manual \(graph["release-version"].name)' || '\(graph["release-version"].name)' }}"
			"runs-on":         nativeEvidence.linux.github.runner
			"timeout-minutes": 5
			if:                "github.ref_type == 'tag'"
			env:               goToolchain
			steps: [
				#SourceCheckout,
				#Toolchain,
				{name: "Validate tag version", env: {CI_COMMIT_TAG: "${{ github.ref_name }}"}, run: commands.version},
			]
		}
		for platform in productEvidence.native {
			"native-\(platform)": #NativeGitHubJob & {_platform: platform}
		}
		for platform in matrixPlatforms {
			"selection-matrix-\(platform)": #MatrixGitHubJob & {_platform: platform}
		}
	}
}

githubRelease: {
	name: "Release"
	defaults: run: shell: "bash"
	env: gitEnvironment & (#MiseConfigurationEnvironment & {_root: "${{ github.workspace }}"})
	"on": {
		"workflow_dispatch": inputs: {
			tag: {
				description: "Existing published v* release to verify"
				required:    true
				type:        "string"
			}
			runner: {
				description: "Native execution environment"
				type:        "choice"
				default:     nativeEvidence.linux.github.runner
				options: [
					nativeEvidence.linux.github.runner,
					// The published linux-arm64 archive runs on the ARM64
					// runner of the same Ubuntu release.
					"\(nativeEvidence.linux.github.runner)-arm",
					nativeEvidence.darwin.github.runner,
				]
			}
			native_lifecycle: {
				description: "Run the existing native lifecycle against the published bytes"
				type:        "boolean"
				default:     false
			}
			baseline_tag: {
				description: "Published predecessor v* release that native_lifecycle upgrades from and rolls back to"
				required:    false
				type:        "string"
			}
		}
	}
	permissions: {
		contents: "read"
		actions:  "read"
	}
	concurrency: {
		group:                "release-${{ github.repository }}-${{ inputs.tag }}-${{ inputs.runner }}"
		"cancel-in-progress": false
	}
	jobs: {
		"release-assets": {
			name:              graph["release-assets"].name
			"runs-on":         "${{ inputs.runner }}"
			"timeout-minutes": 25
			env: {
				MISE_ENABLE_TOOLS:            "${{ inputs.native_lifecycle && (startsWith(inputs.runner, 'macos-') && 'go,gh,node,github:goreleaser/goreleaser,github:indygreg/apple-platform-rs' || 'go,gh,node,github:goreleaser/goreleaser') || 'go,gh' }}"
				GH_TOKEN:                     "${{ github.token }}"
				CI_COMMIT_TAG:                "${{ inputs.tag }}"
				AIGW_RELEASE_ARTIFACT_SIGNER: "${{ vars.AIGW_RELEASE_ARTIFACT_SIGNER }}"
			}
			steps: [
				#SourceCheckout,
				#Toolchain,
				{name: "Validate release version", run: commands.version},
				{
					name: "Materialize provenance trust input"
					env: AIGW_RELEASE_ALLOWED_SIGNERS: "${{ vars.AIGW_RELEASE_ALLOWED_SIGNERS }}"
					run: "mise exec --locked -- go run ./tools/ci trust-input --output \"$RUNNER_TEMP/aigw-allowed-signers\" --github-env \"$GITHUB_ENV\""
				},
				{
					name: "Materialize artifact signature trust"
					env: AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS: "${{ vars.AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS }}"
					run: "mise exec --locked -- go run ./tools/ci trust-input --artifact --output \"$RUNNER_TEMP/aigw-artifact-signers\" --github-env \"$GITHUB_ENV\""
				},
				{
					name: "Verify this peer's exact tag pipeline"
					run:  "mise exec --locked -- go run ./tools/ci release-evidence --repository \"$GITHUB_REPOSITORY\" --workflow verify.yml --tag \"$CI_COMMIT_TAG\" \(githubTagEvidenceJobs)"
				},
				{
					name: "Download this peer's published artifacts"
					run:  #"mise exec --locked -- gh release download "$CI_COMMIT_TAG" --repo "$GITHUB_REPOSITORY" --dir build/artifacts/published"#
				},
				{name: "Verify complete artifacts and signed source", run: commands.artifacts},
				{
					name: "Verify published native lifecycle"
					if:   "inputs.native_lifecycle"
					env: {
						AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE: "ephemeral-host"
						AIGW_BASELINE_TAG:                 "${{ inputs.baseline_tag }}"
					}
					run: #"mise exec --locked -- go run ./tools/release accept-native --artifacts build/artifacts/published --peer=github --repository="$GITHUB_REPOSITORY" --baseline-tag="$AIGW_BASELINE_TAG""#
				},
			]
		}
	}
}
