package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// DBP es el MCP con el que PP planea la base de datos: pmt pp se lo da siempre.
const (
	dbpName       = "dbp"
	dbpDefaultURL = "https://dbp.saulantonio.com/mcp"
	dbpTokenFile  = "tokens/dbp-mcp"
)

// ensurePPDBP agrega DBP a los MCP de PP en cfg. La URL y el archivo del token
// salen de mcp.dbp si ya está; si no, de la entrada dbp de ~/.claude.json o
// los valores por omisión. Si el archivo del token falta, lo crea con el
// Bearer de ~/.claude.json. Sin token, avisa y PP arranca sin DBP.
func (a *App) ensurePPDBP(cfg *Config) {
	pp, ok := cfg.profile("pp")
	if !ok {
		return
	}
	m := cfg.MCP[dbpName]
	claudeURL, claudeToken := claudeGlobalMCP(a.Home, dbpName)
	if m.URL == "" {
		m.URL = orDefault(claudeURL, dbpDefaultURL)
	}
	if m.Token == "" {
		m.Token = dbpTokenFile
	}
	path := filepath.Join(configDir(a.Home), m.Token)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if claudeToken == "" {
			fmt.Fprintf(a.Stderr, "Aviso: PP arranca sin DBP: falta su token en ~/.config/pmt/%s y no hay un MCP dbp con Bearer en ~/.claude.json.\n", m.Token)
			return
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			fmt.Fprintf(a.Stderr, "Aviso: PP arranca sin DBP: no pude guardar su token: %s\n", err)
			return
		}
		if err := writeFileAtomic(path, []byte(claudeToken+"\n"), 0o600); err != nil {
			fmt.Fprintf(a.Stderr, "Aviso: PP arranca sin DBP: no pude guardar su token: %s\n", err)
			return
		}
		fmt.Fprintf(a.Stdout, "Guardé el token de DBP de ~/.claude.json en ~/.config/pmt/%s.\n", m.Token)
	}
	if cfg.MCP == nil {
		cfg.MCP = map[string]MCPConfig{}
	}
	cfg.MCP[dbpName] = m
	if !slices.Contains(pp.MCP, dbpName) {
		pp.MCP = append(pp.MCP, dbpName)
		cfg.Perfiles["pp"] = pp
	}
}

// claudeGlobalMCP es la URL y el Bearer de un MCP HTTP de usuario en
// ~/.claude.json. Vacíos si no está o no se puede leer.
func claudeGlobalMCP(home, name string) (url, token string) {
	raw, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		return "", ""
	}
	var doc struct {
		MCPServers map[string]struct {
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return "", ""
	}
	s, ok := doc.MCPServers[name]
	if !ok {
		return "", ""
	}
	for k, v := range s.Headers {
		if strings.EqualFold(k, "Authorization") {
			if t, ok := strings.CutPrefix(strings.TrimSpace(v), "Bearer "); ok {
				token = strings.TrimSpace(t)
			}
		}
	}
	return s.URL, token
}
