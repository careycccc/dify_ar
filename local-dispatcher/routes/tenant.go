package routes

// TenantConfig 租户配置
type TenantConfig struct {
	BackendURL  string // 后台地址
	FrontendURL string // 前台地址
}

// GetTenantConfig 获取租户配置
func GetTenantConfig(tenantID string) (TenantConfig, bool) {
	tenantConfigs := map[string]TenantConfig{
		"3006": {
			BackendURL:  "3006-tenantadmin.ar666999.club",
			FrontendURL: "3006.arplatsaassit4.club",
		},
		"3007": {
			BackendURL:  "3007-tenantadmin.ar666999.club",
			FrontendURL: "3007.arplatsaassit4.club",
		},
	}

	config, exists := tenantConfigs[tenantID]
	return config, exists
}

// TenantRouterConfig 租户路由表配置
func TenantRouterConfig() map[string]string {
	return map[string]string{
		"tenant_3006_backend":  "/Users/zhangwensi/Desktop/dify_tasks/k6-/k6/tests/api/tenant/3006/backend.test.js",
		"tenant_3006_frontend": "/Users/zhangwensi/Desktop/dify_tasks/k6-/k6/tests/api/tenant/3006/frontend.test.js",
		"tenant_3007_backend":  "/Users/zhangwensi/Desktop/dify_tasks/k6-/k6/tests/api/tenant/3007/backend.test.js",
	}
}
