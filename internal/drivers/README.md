# drivers

## Overview
`drivers` manages local AI CLI discovery, authentication and capability preflight probing, pinned external ACP adapter provisioning, launch command resolution, and Windows-specific binary lookup and CLI updating based on the embedded `adapters.json` manifest.

## Interface
- `Manager`, `NewManager`, `LoadManifest`, `(*Manager).FindSpec`: Manifest loading and driver manager construction (`[discovery.go:Manager]`, `[discovery.go:NewManager]`, `[discovery.go:LoadManifest]`, `[discovery.go:Manager.FindSpec]`, `[discovery.go:adaptersManifestJSON]`)
- `(*Manager).DiscoverCLIs`: Scans and probes all manifest CLIs and returns `[]CLIStatus` (`[discovery.go:Manager.DiscoverCLIs]`, `[discovery.go:CLIStatus]`)
- `(*Manager).LaunchCommand`: Resolves the executable, arguments, and environment (`AgentCommand`) for launching an ACP session (`[discovery.go:Manager.LaunchCommand]`, `[discovery.go:AgentCommand]`)
- `AdaptersDir`, `(*Manager).InstallAdapter`: Resolves `%LOCALAPPDATA%\Kabin\adapters` and installs pinned npm ACP adapters (`[provisioner.go:AdaptersDir]`, `[provisioner.go:Manager.InstallAdapter]`)
- `(*Manager).UpdateCLI`: Invokes an installed CLI's updater on Windows (`[update_windows.go:Manager.UpdateCLI]`)
- Types & constants: `AvailabilityStatus` (`StatusReady`, `StatusAuthRequired`, `StatusMissingAdapter`, `StatusNotInstalled`, `StatusProbeFailed`, `StatusUpdateRequired`, `StatusNeedsRuntime`), `AdapterSpec`, `Manifest`, `ProbeRunner` (`[discovery.go:AvailabilityStatus]`, `[discovery.go:AdapterSpec]`, `[discovery.go:Manifest]`, `[discovery.go:ProbeRunner]`)

## Invariants
- Supported CLI specifications are embedded at compile time from `adapters.json` (`[discovery.go:adaptersManifestJSON]`, `[discovery.go:LoadManifest]`).
- `Manager.DiscoverCLIs` enforces a 5-second timeout per probe (`AuthProbeArgs`, optional `ACPHelpMarker` via `<acpArgs> --help`, Node.js >= 22 + pinned adapter check when `AdapterPkg != ""`, and optional `AccountArgs`) (`[discovery.go:Manager.probeOne]`, `[discovery.go:Manager.nodeForAdapter]`).
- `adapterEntry` requires `node_modules/<adapterPkg>/package.json` to match `spec.PinnedVersion` exactly, declare a non-empty `bin[base(adapterPkg)]` that satisfies `filepath.IsLocal`, and point to an existing regular file (`[discovery.go:adapterEntry]`).
- `Manager.LaunchCommand` requires the CLI binary to be discoverable; it returns the binary directly with `spec.ACPArgs` when `AdapterPkg == ""`, or `node` with the pinned adapter entry point and `spec.BinaryEnv` when `AdapterPkg != ""` (`[discovery.go:Manager.LaunchCommand]`).
- `Manager.InstallAdapter` and `Manager.UpdateCLI` serialize operations via `m.installMu` (`[provisioner.go:Manager.InstallAdapter]`, `[update_windows.go:Manager.UpdateCLI]`).
- `Manager.InstallAdapter` runs `npm-cli.js install` with `--no-audit --no-fund --ignore-scripts --engine-strict --fetch-retries=1 --save-exact` under a 75-second timeout in a staging directory before swapping into `managed/<id>/<pinnedVersion>` (`[provisioner.go:Manager.InstallAdapter]`).
- `Manager.UpdateCLI` only runs when `updateMethod` returns `"direct"` (returning errors for `"store"` WindowsApps Codex and `"guide"` CLIs) and enforces a 3-minute timeout (`[update_windows.go:updateMethod]`, `[update_windows.go:Manager.UpdateCLI]`).
- On Windows, `localAgentPath` falls back from `exec.LookPath` to `~/.local/bin`, `%LOCALAPPDATA%\Microsoft\WindowsApps`, `%LOCALAPPDATA%\agy\bin` (`agy`), `%APPDATA%\npm`, `%ProgramFiles%\nodejs` (`node`/`npm`), and Appx `OpenAI.Codex` lookup (`codex`) (`[lookup_windows.go:localAgentPath]`, `[lookup_windows.go:packagedCodexPath]`).

## Side Effects
- Spawns external processes with `CREATE_NO_WINDOW` (probe commands, `powershell.exe Get-AppxPackage`) or attached to `*winproc.ProcessGroup` (`node`/`npm-cli.js`, CLI updaters), closing `job` on context cancellation/timeout (`[discovery.go:defaultProbeRunner.RunProbe]`, `[lookup_windows.go:packagedCodexPath]`, `[provisioner.go:Manager.InstallAdapter]`, `[update_windows.go:Manager.UpdateCLI]`).
- Creates, writes, renames, and removes directories under `adaptersDir` during `InstallAdapter`, and executes global `npm install` into the binary's directory during `UpdateCLI` (`[provisioner.go:AdaptersDir]`, `[provisioner.go:Manager.InstallAdapter]`, `[update_windows.go:Manager.UpdateCLI]`).
- Acquires `m.installMu` during adapter installation and CLI updates (`[provisioner.go:Manager.InstallAdapter]`, `[update_windows.go:Manager.UpdateCLI]`).

## Verification
- Run: `go test ./internal/drivers/...`
