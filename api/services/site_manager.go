package services

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"deeplumen-homework2-go/config"
	"deeplumen-homework2-go/utils"
)

type SiteMetadata struct {
	Tenant     string    `json:"tenant"`
	DeployedAt time.Time `json:"deployed_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	URL        string    `json:"url"`
	Status     string    `json:"status,omitempty"`
}

// DeploySite extracts the ZIP and atomically replaces the tenant site directory.
func DeploySite(tenant string, zipData []byte) (*SiteMetadata, error) {
	cfg := config.Cfg
	siteDir := filepath.Join(cfg.SitesDir, tenant)
	now := time.Now().UTC()

	// Read old metadata BEFORE touching the filesystem
	deployedAt := now
	status := "created"
	if _, err := os.Stat(siteDir); err == nil {
		status = "updated"
		metaPath := filepath.Join(siteDir, "metadata.json")
		if data, err := os.ReadFile(metaPath); err == nil {
			var oldMeta SiteMetadata
			if json.Unmarshal(data, &oldMeta) == nil && !oldMeta.DeployedAt.IsZero() {
				deployedAt = oldMeta.DeployedAt
			}
		}
	}

	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("invalid ZIP file: %w", err)
	}

	if err := utils.ValidateZip(zr.File); err != nil {
		return nil, err
	}

	// Create temp dir inside SitesDir to ensure same filesystem for os.Rename
	tmpDir, err := os.MkdirTemp(cfg.SitesDir, ".deploy-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir) // clean up on error

	if err := extractZip(zr, tmpDir); err != nil {
		return nil, fmt.Errorf("ZIP extraction failed: %w", err)
	}

	extractedRoot := resolveRoot(tmpDir)

	// Atomic replace
	if _, err := os.Stat(siteDir); err == nil {
		if err := os.RemoveAll(siteDir); err != nil {
			return nil, fmt.Errorf("failed to remove existing site: %w", err)
		}
	}
	if err := os.Rename(extractedRoot, siteDir); err != nil {
		return nil, fmt.Errorf("failed to move site into place: %w", err)
	}

	if err := fixPermissions(siteDir); err != nil {
		return nil, fmt.Errorf("failed to fix permissions: %w", err)
	}

	meta := &SiteMetadata{
		Tenant:     tenant,
		DeployedAt: deployedAt,
		UpdatedAt:  now,
		URL:        fmt.Sprintf("http://%s.%s", tenant, cfg.BaseDomain),
		Status:     status,
	}

	metaData, _ := json.Marshal(meta)
	if err := os.WriteFile(filepath.Join(siteDir, "metadata.json"), metaData, 0644); err != nil {
		return nil, fmt.Errorf("failed to write metadata: %w", err)
	}

	return meta, nil
}

func extractZip(zr *zip.Reader, destDir string) error {
	for _, f := range zr.File {
		destPath := filepath.Join(destDir, filepath.FromSlash(f.Name))

		// Security: ensure path stays within destDir
		if !strings.HasPrefix(destPath, filepath.Clean(destDir)+string(os.PathSeparator)) &&
			destPath != filepath.Clean(destDir) {
			return fmt.Errorf("ZIP entry escapes destination: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		dst, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			rc.Close()
			return err
		}

		_, err = io.Copy(dst, rc)
		rc.Close()
		dst.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// resolveRoot flattens single-root ZIPs (skipping __MACOSX).
func resolveRoot(extractDir string) string {
	entries, err := os.ReadDir(extractDir)
	if err != nil {
		return extractDir
	}

	var filtered []os.DirEntry
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "__MACOSX") {
			filtered = append(filtered, e)
		}
	}

	if len(filtered) == 1 && filtered[0].IsDir() {
		return filepath.Join(extractDir, filtered[0].Name())
	}
	return extractDir
}

func fixPermissions(path string) error {
	return filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.Chmod(p, 0755)
		}
		return os.Chmod(p, 0644)
	})
}

// DeleteSite removes the site directory. Returns true if it existed.
func DeleteSite(tenant string) (bool, error) {
	siteDir := filepath.Join(config.Cfg.SitesDir, tenant)
	if _, err := os.Stat(siteDir); os.IsNotExist(err) {
		return false, nil
	}
	if err := os.RemoveAll(siteDir); err != nil {
		return true, err
	}
	return true, nil
}

// ListSites returns metadata for all deployed sites.
func ListSites() ([]SiteMetadata, error) {
	base := config.Cfg.SitesDir
	entries, err := os.ReadDir(base)
	if err != nil {
		if os.IsNotExist(err) {
			return []SiteMetadata{}, nil
		}
		return nil, err
	}

	var results []SiteMetadata
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metaPath := filepath.Join(base, entry.Name(), "metadata.json")
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var meta SiteMetadata
		if json.Unmarshal(data, &meta) == nil {
			results = append(results, meta)
		}
	}
	return results, nil
}
