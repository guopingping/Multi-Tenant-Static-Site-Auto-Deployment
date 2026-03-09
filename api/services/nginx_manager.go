package services

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"deeplumen-homework2-go/config"
)

const tenantConfTemplate = `server {
    listen 80;
    server_name {{.Tenant}}.{{.BaseDomain}};

    root {{.SiteRoot}};
    index index.html;

    location / {
        try_files $uri $uri/ $uri/index.html =404;
    }
}
`

type templateData struct {
	Tenant     string
	BaseDomain string
	SiteRoot   string
}

func confPath(tenant string) string {
	return filepath.Join(config.Cfg.NginxConfDir, tenant+".conf")
}

// DeployNginxConfig renders the per-tenant config, writes atomically, validates, reloads.
func DeployNginxConfig(tenant string) error {
	cfg := config.Cfg

	tmpl, err := template.New("tenant").Parse(tenantConfTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse nginx template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, templateData{
		Tenant:     tenant,
		BaseDomain: cfg.BaseDomain,
		SiteRoot:   fmt.Sprintf("%s/%s", cfg.SitesDir, tenant),
	}); err != nil {
		return fmt.Errorf("failed to render nginx template: %w", err)
	}

	dst := confPath(tenant)
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return fmt.Errorf("failed to create nginx conf dir: %w", err)
	}

	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write temp nginx config: %w", err)
	}

	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("failed to atomically write nginx config: %w", err)
	}

	if err := ValidateNginxConfig(); err != nil {
		return err
	}
	return ReloadNginx()
}

// RemoveNginxConfig deletes the tenant config and reloads nginx.
func RemoveNginxConfig(tenant string) error {
	p := confPath(tenant)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return nil
	}
	if err := os.Remove(p); err != nil {
		return fmt.Errorf("failed to remove nginx config: %w", err)
	}
	if err := ValidateNginxConfig(); err != nil {
		return err
	}
	return ReloadNginx()
}
