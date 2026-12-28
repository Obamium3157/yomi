package config

import "os"

// Load reads only supported environment variables before pure validation.
func Load() (Config, error) {
	env := make(map[string]string)
	for _, key := range []string{"HTTP_ADDR", "DATABASE_URL", "LOG_LEVEL", "DATABASE_TIMEOUT", "SHUTDOWN_TIMEOUT", "PUBLIC_ORIGIN", "SETUP_TOKEN"} {
		if value, ok := os.LookupEnv(key); ok {
			env[key] = value
		}
	}
	return Parse(env)
}
