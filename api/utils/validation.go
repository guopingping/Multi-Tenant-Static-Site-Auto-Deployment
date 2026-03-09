package utils

import (
	"archive/zip"
	"fmt"
	"regexp"
	"strings"
)

var tenantPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9\-]{0,61}[a-z0-9]$`)

var reservedNames = map[string]struct{}{
	"www": {}, "api": {}, "admin": {}, "mail": {}, "smtp": {}, "ftp": {},
	"ssh": {}, "dev": {}, "staging": {}, "prod": {}, "production": {},
	"test": {}, "demo": {}, "docs": {}, "status": {}, "cdn": {}, "static": {},
	"assets": {}, "media": {}, "blog": {}, "shop": {}, "app": {},
	"dashboard": {}, "portal": {}, "login": {}, "auth": {}, "oauth": {},
	"sso": {}, "vpn": {}, "ns": {}, "ns1": {}, "ns2": {},
}

const maxZipSizeBytes = 500 * 1024 * 1024 // 500 MB

// ValidateTenantName returns an error if the tenant name is invalid or reserved.
func ValidateTenantName(tenant string) error {
	if !tenantPattern.MatchString(tenant) {
		return fmt.Errorf("tenant name must be 2-63 characters, contain only lowercase " +
			"letters, digits, and hyphens, and must start and end with a letter or digit")
	}
	if _, reserved := reservedNames[tenant]; reserved {
		return fmt.Errorf("tenant name '%s' is reserved", tenant)
	}
	return nil
}

// ValidateZip checks for path traversal and ZIP bomb conditions.
func ValidateZip(files []*zip.File) error {
	var totalSize int64
	for _, f := range files {
		name := f.Name
		if strings.HasPrefix(name, "/") {
			return fmt.Errorf("ZIP entry has absolute path: %s", name)
		}
		parts := strings.Split(strings.ReplaceAll(name, "\\", "/"), "/")
		for _, p := range parts {
			if p == ".." {
				return fmt.Errorf("ZIP entry contains path traversal: %s", name)
			}
		}
		totalSize += int64(f.UncompressedSize64)
		if totalSize > maxZipSizeBytes {
			return fmt.Errorf("ZIP contents exceed maximum allowed size of %d MB", maxZipSizeBytes/(1024*1024))
		}
	}
	return nil
}
