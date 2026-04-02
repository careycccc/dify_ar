package main

import (
	"encoding/json"
	"fmt"
	"local-dispatcher/routes"
	"log"
	"net/http"
	"os"
	"os/exec"
)

// ==========================================
// 1. 数据结构定义
// ==========================================

// RequestPayload 接收 Dify 发来的请求
type RequestPayload struct {
	TaskName string            `json:"task_name"` // 任务名称，例如 "create_active", "simulate_play"
	Params   map[string]string `json:"params"`    // 动态参数字典，例如 {"PLATFORM": "3003", "USER_COUNT": "5"}
}

// ResponsePayload 返回给 Dify 的执行结果
type ResponsePayload struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
}

// ==========================================
// 2. 核心命令执行器 (支持注入动态环境变量)
// ==========================================

func runCommand(name string, env map[string]string, args ...string) ResponsePayload {
	cmd := exec.Command(name, args...)

	// 继承宿主机的原有环境变量（防止 k6 或 node 找不到命令）
	cmd.Env = os.Environ()

	// 遍历 Dify 传过来的动态参数，拼装成 KEY=VALUE 注入到此次执行的进程中
	if env != nil {
		for k, v := range env {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	// 捕获标准输出和标准错误
	out, err := cmd.CombinedOutput()
	outputStr := string(out)

	if err != nil {
		log.Printf("命令执行出错: %v", err)
		return ResponsePayload{
			Success: false,
			Output:  outputStr + "\n[Execution Error]: " + err.Error(),
		}
	}

	return ResponsePayload{
		Success: true,
		Output:  outputStr,
	}
}

// ==========================================
// 3. API 自动化处理器 (k6)
// ==========================================

func runAPIHandler(w http.ResponseWriter, r *http.Request) {
	// 只允许 POST 请求
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析 JSON body
	var payload RequestPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 【API 脚本路由表】
	// 注意：请将右侧的路径替换为你电脑上真实的 k6 脚本绝对路径！
	scriptRegistry := routes.RouterConfig()

	// 匹配任务
	targetScript, exists := scriptRegistry[payload.TaskName]
	if !exists {
		errorMsg := fmt.Sprintf("未在 API 路由表中找到任务: '%s'", payload.TaskName)
		log.Println(errorMsg)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(ResponsePayload{Success: false, Output: errorMsg}); err != nil {
			log.Printf("JSON 编码错误: %v", err)
		}
		return
	}

	log.Printf("👉 开始执行 API 任务: [%s] | 注入参数: %v | 脚本路径: %s", payload.TaskName, payload.Params, targetScript)

	// 调用 k6 执行脚本，并将参数注入
	res := runCommand("k6", payload.Params, "run", targetScript)

	// 返回结果给 Dify
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("JSON 编码错误: %v", err)
	}
}

// ==========================================
// 4. UI 自动化处理器 (Playwright)
// ==========================================

func runUIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload RequestPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 【UI 脚本路由表】
	scriptRegistry := map[string]string{
		"home_ui": "/Users/zhangwensi/Desktop/dify_tasks/playwright/tests/home.spec.ts",
		"pay_ui":  "/Users/zhangwensi/Desktop/dify_tasks/playwright/tests/pay.spec.ts",
	}

	targetScript, exists := scriptRegistry[payload.TaskName]
	if !exists {
		errorMsg := fmt.Sprintf("未在 UI 路由表中找到任务: '%s'", payload.TaskName)
		log.Println(errorMsg)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(ResponsePayload{Success: false, Output: errorMsg}); err != nil {
			log.Printf("JSON 编码错误: %v", err)
		}
		return
	}

	log.Printf("👉 开始执行 UI 任务: [%s] | 注入参数: %v | 脚本路径: %s", payload.TaskName, payload.Params, targetScript)

	// 调用 npx playwright 执行脚本，并将参数注入
	res := runCommand("npx", payload.Params, "playwright", "test", targetScript)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("JSON 编码错误: %v", err)
	}
}

// ==========================================
// 5. 主函数：启动服务
// ==========================================

func main() {
	// 注册路由
	http.HandleFunc("/run/ui", runUIHandler)
	http.HandleFunc("/run/api", runAPIHandler)

	port := ":8000"
	log.Printf("🚀 自动化调度中枢已启动，正在监听 http://localhost%s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
