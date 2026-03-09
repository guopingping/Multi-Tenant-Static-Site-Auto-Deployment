package config

import "os"

type Config struct {
	BaseDomain           string
	NginxContainerName   string
	SitesDir             string
	NginxConfDir         string
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func Load() *Config {
	return &Config{
		BaseDomain:         getEnv("BASE_DOMAIN", "deeplumen.me"),
		NginxContainerName: getEnv("NGINX_CONTAINER_NAME", "site-nginx"),
		SitesDir:           getEnv("SITES_DIR", "/sites"),
		NginxConfDir:       getEnv("NGINX_CONF_DIR", "/etc/nginx/conf.d"),
	}
}

var Cfg = Load()
