package routes

// RouterConfig 路由表配置
func RouterConfig() map[string]string {
	return map[string]string{
		"create_active": "/Users/zhangwensi/Desktop/dify_tasks/k6-/k6/tests/api/script/testActive.js",
		"simulate_play": "/Users/zhangwensi/Desktop/dify_tasks/k6-/k6/tests/api/batch/batchRechargeWithdrawWithBet.test.js",
	}
}
