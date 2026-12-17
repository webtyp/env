// Package env reads the environment of a server, a tool or a test: the process environment, KEY_FILE, a .env file
// and the module's keyring, in that order. It is server code: a Cloudflare Worker reads its bindings from its own
// runtime (webtyp.com/cloudflare), never through env.
package env

// AppDomain is the environment variable naming the app's public domain (e.g. "app.example.com").
const AppDomain = "APP_DOMAIN"

// Get returns the value of key or "" if unset.
func Get(key string) string {
	v, _ := Lookup(key)
	return v
}

// GetOr returns the value of key or fallback if unset.
func GetOr(key, fallback string) string {
	if v, ok := Lookup(key); ok {
		return v
	}
	return fallback
}
