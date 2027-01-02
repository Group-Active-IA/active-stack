# playwright-mcp-harness Specification

## Purpose
Defines the `playwright` external harness: it registers Microsoft's official Playwright MCP server, pinned to an exact version, as a local stdio MCP server for Claude, Codex, OpenCode and Antigravity so the agent can drive a real browser (for example, for visual verification against approved mockups).

## Requirements

### Requirement: The catalog declares the `playwright` harness for supported agents

The catalog SHALL offer the pinned local stdio `playwright` harness in Full and Custom for Claude, Codex, OpenCode and Antigravity. Lite SHALL exclude it. The harness remains a soft dependency of `design-mockups`.

#### Scenario: OpenCode Full selection

- **WHEN** Full harnesses are selected for OpenCode
- **THEN** `playwright` is included with an MCP command of `npx` and a pinned package version

#### Scenario: Catalog resolves the harness and loads

- **WHEN** the catalog loads `playwright`
- **THEN** it is an external MCP harness, automatic only in Full, supporting Claude, Codex, OpenCode and Antigravity with no hard dependency

#### Scenario: Included in Full, excluded from Lite

- **WHEN** the Full and Lite lists are built
- **THEN** Full contains `playwright` and Lite does not

#### Scenario: Offered only for supported agents

- **WHEN** the agent-specific list is built for Codex, OpenCode or Antigravity
- **THEN** it offers `playwright`, while unsupported agents do not receive it

### Requirement: The MCP server spec is local stdio and pinned to an exact version

The `playwright` harness SHALL declare a local stdio MCP server named `playwright` launched with `npx` and the package `@playwright/mcp` at an exact semantic version (`MAJOR.MINOR.PATCH`). The arguments MUST NOT reference a floating tag such as `@latest` or `@next`. The harness MUST NOT declare a remote URL.

#### Scenario: Version is pinned

- **WHEN** the `playwright` harness MCP arguments are inspected
- **THEN** exactly one argument names `@playwright/mcp@` followed by an exact `MAJOR.MINOR.PATCH` version, and no argument contains `@latest` or `@next`

#### Scenario: No remote endpoint

- **WHEN** the `playwright` harness is inspected
- **THEN** it has no remote URL and its MCP server name is `playwright`

### Requirement: Installation registers the server for supported agents

Installation SHALL register Playwright as a local stdio server for all four supported agents. OpenCode's `opencode.json` entry SHALL use `type: local` with a combined command array, preserving unrelated MCP entries. It SHALL NOT register an empty remote URL.

#### Scenario: OpenCode local MCP

- **WHEN** Playwright is installed for OpenCode
- **THEN** its `mcp.playwright` entry is enabled, local and runs pinned `npx @playwright/mcp`, while other MCP entries remain present

#### Scenario: Claude receives the server entry

- **WHEN** Playwright is installed for Claude
- **THEN** its MCP config contains the pinned local stdio entry after backing up an existing config

#### Scenario: Other selected agents are untouched

- **WHEN** Playwright is installed with Claude, Codex, OpenCode and an unsupported agent
- **THEN** only the first three receive the server entry

#### Scenario: Existing MCP servers are preserved

- **WHEN** Playwright is installed into a supported agent's config containing other MCP servers
- **THEN** those entries remain and Playwright is added

#### Scenario: Codex receives the server entry

- **WHEN** installed with `codex`
- **THEN** Codex's TOML MCP config contains a single pinned `playwright` stdio entry and reinstalling reports no change

### Requirement: Installation is idempotent

Re-installing `playwright` SHALL NOT duplicate the server entry. When the entry is already up to date, the configuration file MUST NOT be rewritten.

#### Scenario: Re-install reports no change

- **WHEN** `playwright` is installed twice for `claude`
- **THEN** the configuration contains exactly one `playwright` entry and the second install reports it as already installed

### Requirement: Agent scoping does not change harnesses without an agent list

External harnesses that declare no supported-agent list SHALL keep being installed for every selected agent, exactly as before this change.

#### Scenario: Agent-agnostic external still installs for all selected agents

- **WHEN** an external MCP harness with no agent list (such as `context7`) is installed with agents `claude` and `opencode`
- **THEN** both agents' MCP configurations receive its entry

### Requirement: Post-install verification covers supported agents and skips endpoint checks

Post-install verification SHALL check a local MCP configuration entry for Claude, Codex, OpenCode and Antigravity and SHALL NOT run a remote endpoint check for Playwright.

#### Scenario: Verification plan for every supported agent

- **WHEN** verification checks are built for Claude, Codex, OpenCode and Antigravity
- **THEN** there is one hard MCP config check per agent and no endpoint check

#### Scenario: Verify checks for a Claude and OpenCode install

- **WHEN** verification checks are built for Playwright with Claude and OpenCode
- **THEN** each receives a hard local config check and neither receives a remote endpoint check
