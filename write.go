package env

import (
	"os"

	"webtyp.com/fmt"
)

// dotEnvMode is the mode of a .env that WriteAt creates: configuration only (never a secret), readable by the owner.
const dotEnvMode = 0o644

// ErrMultilineValue: a .env line holds one value; a newline would start another key.
var ErrMultilineValue = fmt.Err("env: a .env value cannot span lines")

// WriteAt sets key to value in the .env file at path, as LookupAt reads it back: it replaces the line of that key or
// appends one, keeps every other line, and creates the file if it is missing. Configuration only, never a secret
// (skill secrets): a secret goes to the keyring.
// Example: err := env.WriteAt("SERVER_SSH", "deploy@app.example.com", filepath.Join(root, ".env"))
func WriteAt(key, value, path string) error {
	if fmt.Contains(value, "\n") || fmt.Contains(value, "\r") {
		return ErrMultilineValue
	}
	line := key + "=" + value
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	prefix := key + "="
	var out []string
	replaced := false
	if len(data) > 0 {
		for _, l := range fmt.Split(fmt.Convert(string(data)).TrimSuffix("\n").String(), "\n") {
			if fmt.HasPrefix(l, prefix) {
				if replaced {
					continue // a second line of the same key would shadow nothing: drop it
				}
				l, replaced = line, true
			}
			out = append(out, l)
		}
	}
	if !replaced {
		out = append(out, line)
	}
	return os.WriteFile(path, []byte(fmt.Convert(out).Join("\n").String()+"\n"), dotEnvMode)
}
