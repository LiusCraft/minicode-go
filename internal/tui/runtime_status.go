package tui

import (
	"fmt"
	"strings"
)

// showStatus formats the current configuration and appends it to the conversation view.
func (m *model) showStatus() {
	var sb strings.Builder
	cfg := m.config.RawConfig

	sb.WriteString("── Configuration ────────────────────────\n")
	fmt.Fprintf(&sb, "  Config path:  %s\n", cfg.Path)
	fmt.Fprintf(&sb, "  Model:        %s\n", cfg.Model)
	fmt.Fprintf(&sb, "  Max steps:    %d\n", cfg.MaxSteps)
	fmt.Fprintf(&sb, "  Auto approve: %v\n", cfg.AutoApprove)

	// Providers
	if len(cfg.Providers) > 0 {
		sb.WriteString("\n── Providers ─────────────────────────────\n")
		for name, p := range cfg.Providers {
			fmt.Fprintf(&sb, "  %s\n", name)
			fmt.Fprintf(&sb, "    Type:     %s\n", p.Type)
			if p.BaseURL != "" {
				fmt.Fprintf(&sb, "    Base URL: %s\n", p.BaseURL)
			}
			fmt.Fprintf(&sb, "    API Key:  %s\n", maskKey(p.APIKey))
			if p.AuthType != "" {
				fmt.Fprintf(&sb, "    Auth:     %s\n", p.AuthType)
			}
		}
	}

	// Model catalog
	if len(cfg.Models) > 0 {
		sb.WriteString("\n── Model Catalog ─────────────────────────\n")
		for ref, m := range cfg.Models {
			fmt.Fprintf(&sb, "  %s\n", ref)
			fmt.Fprintf(&sb, "    ID:       %s\n", m.ID)
			if m.Provider != "" {
				fmt.Fprintf(&sb, "    Provider: %s\n", m.Provider)
			}
			if m.ContextWindow > 0 {
				fmt.Fprintf(&sb, "    Context:  %d\n", m.ContextWindow)
			}
			if m.MaxOutputTokens > 0 {
				fmt.Fprintf(&sb, "    Max out:  %d\n", m.MaxOutputTokens)
			}
			if m.SupportsTools != nil {
				fmt.Fprintf(&sb, "    Tools:    %v\n", *m.SupportsTools)
			}
			if m.Temperature != nil {
				fmt.Fprintf(&sb, "    Temp:     %.2f\n", *m.Temperature)
			}
		}
	}

	// MCP Servers
	if len(cfg.MCPServers) > 0 {
		sb.WriteString("\n── MCP Servers ───────────────────────────\n")
		for name, s := range cfg.MCPServers {
			fmt.Fprintf(&sb, "  %s\n", name)
			fmt.Fprintf(&sb, "    Transport: %s\n", s.Transport)
			switch s.Transport {
			case "stdio":
				fmt.Fprintf(&sb, "    Command:   %s\n", s.Command)
				if len(s.Args) > 0 {
					fmt.Fprintf(&sb, "    Args:      %s\n", strings.Join(s.Args, " "))
				}
			case "streamable-http", "sse":
				fmt.Fprintf(&sb, "    URL:       %s\n", s.URL)
			}
			if len(s.Env) > 0 {
				for k := range s.Env {
					fmt.Fprintf(&sb, "    Env:       %s=****\n", k)
				}
			}
		}
	}

	// Agents
	if len(cfg.Agents) > 0 {
		sb.WriteString("\n── Agents ────────────────────────────────\n")
		for name, a := range cfg.Agents {
			fmt.Fprintf(&sb, "  %s\n", name)
			if a.Description != "" {
				fmt.Fprintf(&sb, "    Description: %s\n", a.Description)
			}
			if a.MaxSteps > 0 {
				fmt.Fprintf(&sb, "    Max steps:   %d\n", a.MaxSteps)
			}
			if len(a.Tools) > 0 {
				fmt.Fprintf(&sb, "    Tools:       %s\n", strings.Join(a.Tools, ", "))
			}
			if len(a.Instructions) > 0 {
				fmt.Fprintf(&sb, "    Instructions:\n")
				for _, instr := range a.Instructions {
					fmt.Fprintf(&sb, "      - %s\n", instr)
				}
			}
		}
	}

	// Instructions
	if len(cfg.Instructions) > 0 {
		sb.WriteString("\n── Instructions ──────────────────────────\n")
		for _, instr := range cfg.Instructions {
			fmt.Fprintf(&sb, "  • %s\n", instr)
		}
	}

	// Append as a turn
	text := sb.String()
	m.turns = append(m.turns, turnEntry{User: "/status"})
	m.ensureTurn(len(m.turns) - 1)
	idx := len(m.turns) - 1
	m.turns[idx].Events = append(m.turns[idx].Events, turnEvent{
		Kind: turnEventAssistant,
		Text: text,
	})
	m.statusText = "Ready"
	m.viewport.GotoBottom()
}

// maskKey masks all but the first 6 characters of an API key.
func maskKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) <= 6 {
		return "****"
	}
	return key[:6] + "****"
}
