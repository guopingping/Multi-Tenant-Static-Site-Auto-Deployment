package handlers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"deeplumen-homework2-go/models"
	"deeplumen-homework2-go/services"
	"deeplumen-homework2-go/utils"
)

// Deploy handles POST /deploy
func Deploy(c *gin.Context) {
	tenant := c.PostForm("tenant")
	if tenant == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Detail: "tenant field is required"})
		return
	}

	if err := utils.ValidateTenantName(tenant); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Detail: err.Error()})
		return
	}

	fileHeader, err := c.FormFile("site_package")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Detail: "site_package file is required"})
		return
	}

	filename := fileHeader.Filename
	if len(filename) < 4 || filename[len(filename)-4:] != ".zip" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Detail: "site_package must be a .zip file"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: "failed to open uploaded file"})
		return
	}
	defer file.Close()

	zipData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: "failed to read uploaded file"})
		return
	}

	meta, err := services.DeploySite(tenant, zipData)
	if err != nil {
		status := http.StatusInternalServerError
		// ValidationErrors from ZIP checks are 400
		c.JSON(status, models.ErrorResponse{Detail: "site deployment failed: " + err.Error()})
		return
	}

	if err := services.DeployNginxConfig(tenant); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: "nginx config error: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, models.DeployResponse{
		Tenant:     meta.Tenant,
		URL:        meta.URL,
		Status:     meta.Status,
		DeployedAt: meta.DeployedAt,
		UpdatedAt:  meta.UpdatedAt,
	})
}

// ListSites handles GET /sites
func ListSites(c *gin.Context) {
	metas, err := services.ListSites()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: err.Error()})
		return
	}

	sites := make([]models.SiteInfo, 0, len(metas))
	for _, m := range metas {
		sites = append(sites, models.SiteInfo{
			Tenant:     m.Tenant,
			URL:        m.URL,
			DeployedAt: m.DeployedAt,
			UpdatedAt:  m.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, models.SitesListResponse{
		Sites: sites,
		Total: len(sites),
	})
}

// RemoveSite handles DELETE /sites/:tenant
func RemoveSite(c *gin.Context) {
	tenant := c.Param("tenant")

	existed, err := services.DeleteSite(tenant)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: err.Error()})
		return
	}
	if !existed {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Detail: "tenant '" + tenant + "' not found"})
		return
	}

	if err := services.RemoveNginxConfig(tenant); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Detail: "nginx config removal error: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// Dashboard handles GET /dashboard
func Dashboard(c *gin.Context) {
	tenants := []string{}
	files, err := os.ReadDir(ts.SiteRoot)
	if err != nil {
		c.String(http.StatusInternalServerError, "read sites directory error: %v", err)
		return
	}
	for _, f := range files {
		if f.IsDir() {
			tenants = append(tenants, f.Name())
		}
	}

	// convert tenants to string
	html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>租户站点管理</title>
		<style>
			body { font-family: Arial; margin: 20px; }
			.card { border: 1px solid #ddd; padding: 15px; margin: 10px 0; border-radius: 5px; }
			button { background: #007bff; color: white; border: none; padding: 8px 15px; border-radius: 3px; cursor: pointer; }
			button.danger { background: #dc3545; }
			form { margin: 20px 0; }
			input, file { margin: 5px 0; padding: 8px; width: 300px; }
		</style>
	</head>
	<body>
		<h1>多租户静态站点管理</h1>
		
		<!-- 部署站点表单 -->
		<form action="/deploy" method="post" enctype="multipart/form-data">
			<h3>部署新站点</h3>
			<div>
				<label>租户名：</label>
				<input type="text" name="tenant" placeholder="例如：user1" required>
			</div>
			<div>
				<label>站点包（zip）：</label>
				<input type="file" name="site_package" accept=".zip" required>
			</div>
			<button type="submit">部署</button>
		</form>

		<!-- 租户列表 -->
		<h3>已部署租户</h3>
		%s
	</body>
	</html>
	`, renderTenantList(tenants))

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
})

// render dashboard tenants list
func renderTenantList(tenants []string) string {
	if len(tenants) == 0 {
		return "<p>no tenants</p>"
	}

	var buf strings.Builder
	for _, t := range tenants {
		buf.WriteString(fmt.Sprintf(`
		<div class="card">
			<h4>%s</h4>
			<p>访问地址：<a href="https://%s.deeplumen.com" target="_blank">https://%s.deeplumen.com</a></p>
			<button class="danger" onclick="deleteSite('%s')">删除</button>
		</div>
		`, t, t, t, t))
	}

	// remove site script
	buf.WriteString(`
	<script>
		function deleteSite(tenant) {
			if (confirm('确定删除租户' + tenant + '的站点吗？')) {
				fetch('/site/' + tenant, {
					method: 'DELETE'
				}).then(res => res.json()).then(data => {
					alert(data.message);
					location.reload();
				}).catch(err => {
					alert('删除失败: ' + err);
				});
			}
		}
	</script>
	`)

	return buf.String()
}

// Health handles GET /health
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
}
