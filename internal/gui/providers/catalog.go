// Package providers projects Active Stack data into GUI response types.
package providers

import (
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// LocalizedText fixes the supported locales in the v1 response.
type LocalizedText struct {
	ES string `json:"es"`
	EN string `json:"en"`
}

// CatalogSnapshot contains display metadata from the embedded catalog, without
// installation commands, MCP arguments, or environment variables.
type CatalogSnapshot struct {
	SchemaVersion int              `json:"schemaVersion"`
	Harnesses     []CatalogHarness `json:"harnesses"`
	Starters      []CatalogStarter `json:"starters"`
}

type CatalogHarness struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Description     LocalizedText       `json:"description"`
	LongDescription LocalizedText       `json:"longDescription"`
	Type            model.HarnessType   `json:"type"`
	Scope           model.ScopeKind     `json:"scope"`
	AllAgents       bool                `json:"allAgents"`
	Agents          []model.Agent       `json:"agents"`
	InstallModes    []model.InstallMode `json:"installModes"`
	DependsOn       []string            `json:"dependsOn"`
	ThirdParty      bool                `json:"thirdParty"`
}

type CatalogStarter struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Description     LocalizedText `json:"description"`
	LongDescription LocalizedText `json:"longDescription"`
	Harnesses       []string      `json:"harnesses"`
	Includes        []string      `json:"includes"`
	MCPNames        []string      `json:"mcpNames"`
}

func ProjectCatalog(c *catalog.Catalog) CatalogSnapshot {
	snapshot := CatalogSnapshot{
		SchemaVersion: 1,
		Harnesses:     make([]CatalogHarness, 0, len(c.Harnesses)),
		Starters:      make([]CatalogStarter, 0, len(c.Starters)),
	}
	for _, harness := range c.Harnesses {
		scope := harness.Scope
		if scope == "" {
			scope = model.ScopeGlobal
		}
		snapshot.Harnesses = append(snapshot.Harnesses, CatalogHarness{
			ID: harness.ID, Name: harness.Name, Type: harness.Type, Scope: scope,
			Description:     catalogText(harness.Description),
			LongDescription: catalogText(harness.LongDescription),
			AllAgents:       len(harness.Agents) == 0,
			Agents:          append([]model.Agent{}, harness.Agents...),
			InstallModes:    append([]model.InstallMode{}, harness.InstallModes...),
			DependsOn:       append([]string{}, harness.DependsOn...),
			ThirdParty:      harness.ThirdParty,
		})
	}
	for _, starter := range c.Starters {
		mcps := make([]string, 0, len(starter.MCPs))
		for _, mcp := range starter.MCPs {
			mcps = append(mcps, mcp.Name)
		}
		snapshot.Starters = append(snapshot.Starters, CatalogStarter{
			ID: starter.ID, Name: starter.Name,
			Description:     catalogText(starter.Description),
			LongDescription: catalogText(starter.LongDescription),
			Harnesses:       append([]string{}, starter.Harnesses...),
			Includes:        append([]string{}, starter.Includes...),
			MCPNames:        mcps,
		})
	}
	return snapshot
}

func catalogText(s model.LocalizedText) LocalizedText {
	return LocalizedText{ES: s["es"], EN: s["en"]}
}
