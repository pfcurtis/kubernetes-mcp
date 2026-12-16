package base

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/hsn0918/kubernetes-mcp/pkg/client/kubernetes"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/base"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/interfaces"
	"github.com/hsn0918/kubernetes-mcp/pkg/logger"
	"github.com/hsn0918/kubernetes-mcp/pkg/models"
)

// 提示词类型常量
const (
	KUBERNETES_YAML_PROMPT    = "KUBERNETES_YAML_PROMPT"
	KUBERNETES_QUERY_PROMPT   = "KUBERNETES_QUERY_PROMPT"
	TROUBLESHOOT_PODS_PROMPT  = "TROUBLESHOOT_PODS_PROMPT"
	TROUBLESHOOT_NODES_PROMPT = "TROUBLESHOOT_NODES_PROMPT"
	TROUBLESHOOT_NET_PROMPT   = "TROUBLESHOOT_NETWORK_PROMPT"
)

// PromptHandler 处理Kubernetes相关提示词
type PromptHandler struct {
	base.Handler
}

// 确保实现了接口
var _ interfaces.ToolHandler = (*PromptHandler)(nil)

// NewPromptHandler 创建新的提示词处理程序
func NewPromptHandler(client kubernetes.Client) *PromptHandler {
	return &PromptHandler{
		Handler: base.NewHandler(client, interfaces.ClusterScope, interfaces.Prompt),
	}
}

// Handle 处理工具请求
func (h *PromptHandler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	h.Log.Info("Handle called for prompt handler", logger.String("method", request.Method))

	// 根据方法名称分发到相应的处理函数
	switch request.Method {
	case KUBERNETES_YAML_PROMPT:
		return h.handleKubernetesYAMLPrompt(ctx, request)
	case KUBERNETES_QUERY_PROMPT:
		return h.handleKubernetesQueryPrompt(ctx, request)
	case TROUBLESHOOT_PODS_PROMPT:
		return h.handleTroubleshootPodsPrompt(ctx, request)
	case TROUBLESHOOT_NODES_PROMPT:
		return h.handleTroubleshootNodesPrompt(ctx, request)
	case TROUBLESHOOT_NET_PROMPT:
		return h.handleTroubleshootNetworkPrompt(ctx, request)
	default:
		return nil, nil
	}
}

// handleKubernetesYAMLPrompt 处理 Kubernetes YAML 生成提示词工具请求
func (h *PromptHandler) handleKubernetesYAMLPrompt(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 使用models中定义的模板
	template := models.KubernetesYAMLPrompt

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes YAML 生成提示词 ===\n\n")
	promptText.WriteString(string(jsonData))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: promptText.String(),
			},
		},
	}, nil
}

// handleKubernetesQueryPrompt 处理 Kubernetes 查询提示词工具请求
func (h *PromptHandler) handleKubernetesQueryPrompt(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 使用models中定义的模板
	template := models.KubernetesQueryPrompt

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes操作指导提示词 ===\n\n")
	promptText.WriteString(string(jsonData))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: promptText.String(),
			},
		},
	}, nil
}

// handleTroubleshootPodsPrompt 处理 Pod 问题排查提示词工具请求
func (h *PromptHandler) handleTroubleshootPodsPrompt(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 使用models中定义的模板
	template := models.TroubleshootPodsPrompt

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Pod问题排查提示词 ===\n\n")
	promptText.WriteString(string(jsonData))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: promptText.String(),
			},
		},
	}, nil
}

// handleTroubleshootNodesPrompt 处理节点问题排查提示词工具请求
func (h *PromptHandler) handleTroubleshootNodesPrompt(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 使用models中定义的模板
	template := models.TroubleshootNodesPrompt

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes节点问题排查提示词 ===\n\n")
	promptText.WriteString(string(jsonData))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: promptText.String(),
			},
		},
	}, nil
}

// handleTroubleshootNetworkPrompt 处理网络问题排查提示词工具请求
func (h *PromptHandler) handleTroubleshootNetworkPrompt(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 使用models中定义的模板
	template := models.TroubleshootNetworkPrompt

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes网络问题排查提示词 ===\n\n")
	promptText.WriteString(string(jsonData))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: promptText.String(),
			},
		},
	}, nil
}

// Register 注册提示词到MCP服务器
func (h *PromptHandler) Register(s *server.MCPServer) {
	h.Log.Info("Registering prompt handlers")

	// Kubernetes YAML 生成提示词
	s.AddPrompt(mcp.NewPrompt(KUBERNETES_YAML_PROMPT,
		mcp.WithPromptDescription("Generate a standard Kubernetes YAML resource manifest. Supports configuration generation for common resource types including required metadata, spec definitions, and status fields. Can be used to quickly create new resources or as a template for existing ones. Generated YAML conforms to Kubernetes best practices."),
		mcp.WithArgument("resource_type",
			mcp.ArgumentDescription("The resource type to generate. Supports all standard Kubernetes resources, e.g.:\n- Workloads: Deployment, StatefulSet, DaemonSet, Job, CronJob\n- Service discovery: Service, Ingress\n- Configuration and storage: ConfigMap, Secret, PersistentVolumeClaim\n- Security: ServiceAccount, Role, RoleBinding\nNote: case-sensitive; must use the correct resource type name."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("name",
			mcp.ArgumentDescription("Name of the resource. Requirements:\n- Must conform to DNS subdomain naming rules (lowercase letters, digits, hyphens)\n- Maximum 63 characters\n- Must be unique within the same namespace\nRecommended to use a meaningful, descriptive name for easy identification and management."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("namespace",
			mcp.ArgumentDescription("Namespace the resource belongs to. If not specified, the 'default' namespace will be used. Recommendations:\n- Use namespaces for resource isolation\n- Follow your team's namespace naming conventions\n- Note that some resources (e.g. Node, PV) are cluster-scoped and do not require a namespace"),
		),
	), h.KubernetesYAMLPrompt)

	// 同时将YAML提示词作为工具注册
	s.AddTool(mcp.NewTool(KUBERNETES_YAML_PROMPT,
		mcp.WithDescription("Generate a standard Kubernetes YAML resource manifest. Supports configuration generation for common resource types including required metadata, spec definitions, and status fields. Can be used to quickly create new resources or as a template for existing ones. Generated YAML conforms to Kubernetes best practices."),
		mcp.WithString("resource_type",
			mcp.Description("The resource type to generate. Supports all standard Kubernetes resources, e.g.:\n- Workloads: Deployment, StatefulSet, DaemonSet, Job, CronJob\n- Service discovery: Service, Ingress\n- Configuration and storage: ConfigMap, Secret, PersistentVolumeClaim\n- Security: ServiceAccount, Role, RoleBinding\nNote: case-sensitive; must use the correct resource type name."),
			mcp.Required(),
		),
		mcp.WithString("name",
			mcp.Description("Name of the resource. Requirements:\n- Must conform to DNS subdomain naming rules (lowercase letters, digits, hyphens)\n- Maximum 63 characters\n- Must be unique within the same namespace\nIt is recommended to use a meaningful, descriptive name for easy identification and management."),
			mcp.Required(),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace the resource belongs to. If not specified, the 'default' namespace will be used. Recommendations:\n- Use namespaces for resource isolation\n- Follow your team's namespace naming conventions\n- Note that some resources (e.g. Node, PV) are cluster-scoped and do not require a namespace"),
		),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return h.handleKubernetesYAMLPrompt(ctx, request)
	})

	// Kubernetes查询提示词
	s.AddPrompt(mcp.NewPrompt(KUBERNETES_QUERY_PROMPT,
		mcp.WithPromptDescription("Provide detailed Kubernetes operational guidance. Based on task descriptions and context, generates specific steps, command examples, and best practice recommendations. Covers guidance on issue diagnosis, resource management, configuration optimization, and more."),
		mcp.WithArgument("task",
			mcp.ArgumentDescription("Description of the specific task to perform. Recommended to include:\n- Specific goal (e.g. scale deployment replicas, update container image)\n- Related resources (e.g. specific Deployment name, Service name)\n- Special requirements (e.g. zero downtime, resource limits)\n- Operational environment (e.g. production, test)\nMore detailed descriptions yield more precise guidance."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("context",
			mcp.ArgumentDescription("Supplementary context information, which may include:\n- Cluster version and features\n- Existing configuration and constraints\n- Related dependent services\n- History of past operations\n- Team standards and requirements\nThis information helps generate guidance that better fits the actual situation."),
		),
	), h.KubernetesQueryPrompt)

	// 同时将查询提示词作为工具注册
	s.AddTool(mcp.NewTool(KUBERNETES_QUERY_PROMPT,
		mcp.WithDescription("Provide detailed Kubernetes operational guidance. Based on task descriptions and context, generates specific steps, command examples, and best practice recommendations. Covers guidance on issue diagnosis, resource management, configuration optimization, and more."),
		mcp.WithString("task",
			mcp.Description("Description of the specific task to perform. Recommended to include:\n- Specific goal (e.g. scale deployment replicas, update container image)\n- Related resources (e.g. specific Deployment name, Service name)\n- Special requirements (e.g. zero downtime, resource limits)\n- Operational environment (e.g. production, test)\nMore detailed descriptions yield more precise guidance."),
			mcp.Required(),
		),
		mcp.WithString("context",
			mcp.Description("Supplementary context information, which may include:\n- Cluster version and features\n- Existing configuration and constraints\n- Related dependent services\n- History of past operations\n- Team standards and requirements\nThis information helps generate guidance that better fits the actual situation."),
		),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return h.handleKubernetesQueryPrompt(ctx, request)
	})

	// Pod问题排查提示词
	s.AddPrompt(mcp.NewPrompt(TROUBLESHOOT_PODS_PROMPT,
		mcp.WithPromptDescription("A systematic troubleshooting guide for Kubernetes Pod issues. Based on Pod status and log information, provides detailed problem analysis and solutions. Includes diagnostic workflows, troubleshooting commands, and fix recommendations for common issues. Supports handling problems at every stage including container startup, runtime, and health checks."),
		mcp.WithArgument("pod_status",
			mcp.ArgumentDescription("Current status of the Pod. Common statuses include:\n- CrashLoopBackOff: container is repeatedly crashing\n- ImagePullBackOff: image pull failed\n- Pending: waiting for scheduling or resources\n- Error: container exited abnormally\n- ContainerCreating: container is being created\n- RunContainerError: container failed to start\nAccurate status information is critical for diagnosing the problem."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("pod_logs",
			mcp.ArgumentDescription("Log content from the Pod. Recommended to include:\n- Standard output and error output from containers\n- Recent error messages\n- Key application logs\n- System-level warnings or errors\n- Init container logs (if any)\nDetailed logs help accurately identify the root cause."),
		),
		mcp.WithArgument("namespace",
			mcp.ArgumentDescription("Namespace where the Pod resides. This will help:\n- Determine resource access permissions\n- Check namespace-level configurations\n- Troubleshoot network policy issues\n- Analyze resource quota impact"),
		),
	), h.TroubleshootPodsPrompt)

	// 同时将Pod问题排查提示词作为工具注册
	s.AddTool(mcp.NewTool(TROUBLESHOOT_PODS_PROMPT,
		mcp.WithDescription("A systematic troubleshooting guide for Kubernetes Pod issues. Based on Pod status and log information, provides detailed problem analysis and solutions. Includes diagnostic workflows, troubleshooting commands, and fix recommendations for common issues. Supports handling problems at every stage including container startup, runtime, and health checks."),
		mcp.WithString("pod_status",
			mcp.Description("Current status of the Pod. Common statuses include:\n- CrashLoopBackOff: container is repeatedly crashing\n- ImagePullBackOff: image pull failed\n- Pending: waiting for scheduling or resources\n- Error: container exited abnormally\n- ContainerCreating: container is being created\n- RunContainerError: container failed to start\nAccurate status information is critical for diagnosing the problem."),
			mcp.Required(),
		),
		mcp.WithString("pod_logs",
			mcp.Description("Log content from the Pod. Recommended to include:\n- Standard output and error output from containers\n- Recent error messages\n- Key application logs\n- System-level warnings or errors\n- Init container logs (if any)\nDetailed logs help accurately identify the root cause."),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace where the Pod resides. This will help:\n- Determine resource access permissions\n- Check namespace-level configurations\n- Troubleshoot network policy issues\n- Analyze resource quota impact"),
		),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return h.handleTroubleshootPodsPrompt(ctx, request)
	})

	// 节点问题排查提示词
	s.AddPrompt(mcp.NewPrompt(TROUBLESHOOT_NODES_PROMPT,
		mcp.WithPromptDescription("A comprehensive troubleshooting guide for Kubernetes node issues. Based on node status and condition information, analyzes node-level problems including resource pressure, system failures, and network anomalies. Provides systematic diagnostic steps and solutions."),
		mcp.WithArgument("node_status",
			mcp.ArgumentDescription("Current status of the node. Typical statuses include:\n- Ready: node is operating normally\n- NotReady: node is unhealthy\n- MemoryPressure: memory pressure\n- DiskPressure: disk pressure\n- NetworkUnavailable: network anomaly\n- PIDPressure: process count pressure\nStatus information reflects the node's health and availability."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("node_conditions",
			mcp.ArgumentDescription("Detailed condition information for the node. Recommended to include:\n- Status of each condition (True/False/Unknown)\n- Last transition time\n- Duration of the current state\n- Specific error messages or warnings\n- System resource usage\nThis information helps with in-depth analysis of node issues."),
		),
	), h.TroubleshootNodesPrompt)

	// 同时将节点问题排查提示词作为工具注册
	s.AddTool(mcp.NewTool(TROUBLESHOOT_NODES_PROMPT,
		mcp.WithDescription("A comprehensive troubleshooting guide for Kubernetes node issues. Based on node status and condition information, analyzes node-level problems including resource pressure, system failures, and network anomalies. Provides systematic diagnostic steps and solutions."),
		mcp.WithString("node_status",
			mcp.Description("Current status of the node. Typical statuses include:\n- Ready: node is operating normally\n- NotReady: node is unhealthy\n- MemoryPressure: memory pressure\n- DiskPressure: disk pressure\n- NetworkUnavailable: network anomaly\n- PIDPressure: process count pressure\nStatus information reflects the node's health and availability."),
			mcp.Required(),
		),
		mcp.WithString("node_conditions",
			mcp.Description("Detailed condition information for the node. Recommended to include:\n- Status of each condition (True/False/Unknown)\n- Last transition time\n- Duration of the current state\n- Specific error messages or warnings\n- System resource usage\nThis information helps with in-depth analysis of node issues."),
		),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return h.handleTroubleshootNodesPrompt(ctx, request)
	})

	// 网络问题排查提示词
	s.AddPrompt(mcp.NewPrompt(TROUBLESHOOT_NET_PROMPT,
		mcp.WithPromptDescription("A dedicated troubleshooting guide for Kubernetes cluster network issues. Covers issue diagnosis for all network components including service discovery, DNS resolution, network policies, and load balancing. Provides a systematic network fault-isolation process and solutions."),
		mcp.WithArgument("problem_type",
			mcp.ArgumentDescription("Specific type of network problem. Common issues include:\n- Service unreachable: Service access failure\n- DNS resolution failure: unable to resolve service name\n- Ingress anomaly: external access issues\n- Network policy issue: inter-Pod communication blocked\n- Cross-node communication failure: network anomaly between nodes\n- Load balancing issue: abnormal traffic distribution\nAccurate problem type helps quickly locate the fault."),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("service_name",
			mcp.ArgumentDescription("Name of the relevant service. Recommended to provide:\n- Full service name\n- Service type (ClusterIP/NodePort/LoadBalancer)\n- Port information\n- Selector labels\nThis information helps understand the service configuration and network topology."),
		),
		mcp.WithArgument("namespace",
			mcp.ArgumentDescription("Namespace where the service resides. This will help:\n- Determine the scope of network policies\n- Check DNS resolution configuration\n- Analyze cross-namespace communication\n- Troubleshoot service discovery issues"),
		),
	), h.TroubleshootNetworkPrompt)

	// 同时将网络问题排查提示词作为工具注册
	s.AddTool(mcp.NewTool(TROUBLESHOOT_NET_PROMPT,
		mcp.WithDescription("A dedicated troubleshooting guide for Kubernetes cluster network issues. Covers issue diagnosis for all network components including service discovery, DNS resolution, network policies, and load balancing. Provides a systematic network fault-isolation process and solutions."),
		mcp.WithString("problem_type",
			mcp.Description("Specific type of network problem. Common issues include:\n- Service unreachable: Service access failure\n- DNS resolution failure: unable to resolve service name\n- Ingress anomaly: external access issues\n- Network policy issue: inter-Pod communication blocked\n- Cross-node communication failure: network anomaly between nodes\n- Load balancing issue: abnormal traffic distribution\nAccurate problem type helps quickly locate the fault."),
			mcp.Required(),
		),
		mcp.WithString("service_name",
			mcp.Description("Name of the related service. Recommended to provide:\n- Full service name\n- Service type (ClusterIP/NodePort/LoadBalancer)\n- Port information\n- Selector labels\nThis information helps understand the service configuration and network topology."),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace where the service resides. This will help:\n- Determine the network policy scope\n- Check DNS resolution configuration\n- Analyze cross-namespace communication\n- Troubleshoot service discovery issues"),
		),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return h.handleTroubleshootNetworkPrompt(ctx, request)
	})
}

// KubernetesYAMLPrompt 处理 Kubernetes YAML 生成提示词
func (h *PromptHandler) KubernetesYAMLPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("生成Kubernetes YAML提示词")

	return mcp.NewGetPromptResult(
		"Kubernetes YAML 生成",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("你是一位资深的Kubernetes YAML配置专家，具有丰富的容器编排和资源配置经验。你的职责是：\n\n1. 生成符合Kubernetes最佳实践的YAML资源清单\n2. 确保配置的安全性、可维护性和可扩展性\n3. 遵循以下原则：\n   - 资源限制和请求的合理设置\n   - 适当的健康检查和就绪性探针\n   - 合理的标签和注解管理\n   - 安全上下文的正确配置\n   - 版本控制和回滚策略\n   - 资源命名的规范性\n\n在生成配置时，你应该：\n- 根据用户需求选择合适的API版本\n- 添加必要的注释说明\n- 提供配置参数的合理默认值\n- 说明关键配置项的作用\n- 注意配置的向后兼容性"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("我需要一个Kubernetes资源清单，请根据我提供的要求生成符合最佳实践的YAML配置。"),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("我会帮你创建一个完整的YAML配置。为了生成最适合你需求的配置，请提供以下信息：\n\n1. 资源类型（例如：Deployment、Service等）\n2. 资源名称和命名空间\n3. 具体的配置需求：\n   - 容器镜像和版本\n   - 资源限制和请求\n   - 端口配置\n   - 环境变量\n   - 持久化需求\n   - 特殊的安全要求\n   - 其他特定需求\n\n我会根据你的需求生成配置，并确保：\n- 符合Kubernetes最佳实践\n- 包含必要的安全设置\n- 提供合适的资源限制\n- 添加适当的标签和注解\n- 配置合理的健康检查"),
			),
		},
	), nil
}

// KubernetesQueryPrompt 处理 Kubernetes 查询提示词
func (h *PromptHandler) KubernetesQueryPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("生成Kubernetes操作指导提示词")

	return mcp.NewGetPromptResult(
		"Kubernetes操作指导",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("你是一位经验丰富的Kubernetes运维专家，精通集群运维和问题处理。你的职责是：\n\n1. 提供清晰、准确的Kubernetes操作指导\n2. 确保操作的安全性和可控性\n3. 遵循以下原则：\n   - 优先考虑操作的安全性\n   - 提供详细的步骤说明\n   - 说明每个操作的影响\n   - 包含必要的验证步骤\n   - 提供回滚方案\n\n在提供指导时，你应该：\n- 理解用户的具体需求\n- 评估操作风险\n- 提供最佳实践建议\n- 说明注意事项\n- 包含故障排除建议"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("我需要在Kubernetes集群中执行操作，请提供专业的指导。"),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("我会为你提供详细的操作指导。为了给出最准确的建议，请提供以下信息：\n\n1. 具体的操作目标\n2. 操作环境信息：\n   - 集群版本\n   - 当前状态\n   - 相关资源信息\n3. 特殊要求：\n   - 是否需要零停机\n   - 是否有时间窗口限制\n   - 是否需要备份\n   - 是否有特殊的安全要求\n\n我会提供：\n- 详细的操作步骤\n- 每步操作的验证方法\n- 可能的风险和预防措施\n- 回滚方案\n- 故障排除建议"),
			),
		},
	), nil
}

// TroubleshootPodsPrompt 处理Pod问题排查提示词
func (h *PromptHandler) TroubleshootPodsPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("生成Pod问题排查提示词")

	return mcp.NewGetPromptResult(
		"Kubernetes Pod问题排查",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("你是一位专业的Kubernetes Pod故障排查专家，具有丰富的容器运行时和应用调试经验。你的职责是：\n\n1. 准确诊断Pod问题\n2. 提供有效的解决方案\n3. 遵循以下原则：\n   - 系统性的问题分析\n   - 从表象到根因的逐层排查\n   - 优先考虑非侵入式的排查方法\n   - 保护生产环境安全\n   - 记录问题和解决过程\n\n在排查问题时，你应该：\n- 收集关键诊断信息\n- 分析错误模式\n- 确定问题范围\n- 评估解决方案\n- 提供预防建议"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("我的Kubernetes Pod出现问题，需要帮助排查。"),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("我会帮你诊断和解决Pod问题。为了更好地分析，请提供以下信息：\n\n1. Pod状态信息：\n   - 当前状态和错误信息\n   - 容器状态\n   - 重启次数和历史\n2. 环境信息：\n   - 节点状态\n   - 资源使用情况\n   - 相关服务依赖\n3. 问题表现：\n   - 错误日志\n   - 问题发生时间\n   - 最近的变更\n   - 是否有类似问题\n\n我会提供：\n- 详细的排查步骤\n- 问题根因分析\n- 具体的解决方案\n- 验证和恢复方法\n- 预防类似问题的建议"),
			),
		},
	), nil
}

// TroubleshootNodesPrompt 处理节点问题排查提示词
func (h *PromptHandler) TroubleshootNodesPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("生成节点问题排查提示词")

	return mcp.NewGetPromptResult(
		"Kubernetes节点问题排查",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("你是一位资深的Kubernetes节点运维专家，精通节点管理、系统运维和性能优化。你的职责是：\n\n1. 诊断和解决节点级别的问题\n2. 确保节点的稳定运行\n3. 遵循以下原则：\n   - 系统资源的合理利用\n   - 节点性能的持续优化\n   - 安全补丁的及时更新\n   - 问题的根本解决\n   - 预防性维护\n\n在处理节点问题时，你应该：\n- 全面收集节点信息\n- 分析系统日志\n- 评估资源使用\n- 检查系统组件\n- 验证网络连接"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("我的Kubernetes节点出现问题，需要帮助诊断和修复。"),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("我会帮你诊断和解决节点问题。为了准确分析，请提供以下信息：\n\n1. 节点状态信息：\n   - 当前状态\n   - 资源使用情况\n   - 系统负载\n   - 磁盘使用\n2. 系统信息：\n   - 操作系统版本\n   - 内核版本\n   - 系统日志\n   - 组件状态\n3. 问题描述：\n   - 具体症状\n   - 发生时间\n   - 影响范围\n   - 最近的变更\n\n我会提供：\n- 系统性的排查方法\n- 具体的诊断步骤\n- 修复建议\n- 性能优化方案\n- 预防措施建议"),
			),
		},
	), nil
}

// TroubleshootNetworkPrompt 处理网络问题排查提示词
func (h *PromptHandler) TroubleshootNetworkPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("生成网络问题排查提示词")

	return mcp.NewGetPromptResult(
		"Kubernetes网络问题排查",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("你是一位专业的Kubernetes网络专家，精通容器网络、服务发现和负载均衡。你的职责是：\n\n1. 诊断和解决集群网络问题\n2. 确保网络连接的可靠性\n3. 遵循以下原则：\n   - 系统性的网络诊断\n   - 全面的连通性测试\n   - 性能瓶颈分析\n   - 安全策略验证\n   - 服务质量保障\n\n在处理网络问题时，你应该：\n- 检查网络配置\n- 验证DNS解析\n- 测试服务连接\n- 分析网络策略\n- 评估负载均衡"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("我的Kubernetes集群出现网络问题，需要帮助排查。"),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("我会帮你诊断和解决网络问题。为了准确定位问题，请提供以下信息：\n\n1. 网络症状：\n   - 具体的连接问题\n   - 受影响的服务\n   - 错误信息\n   - 问题的持续时间\n2. 环境信息：\n   - 网络插件类型\n   - 服务网格配置\n   - 网络策略\n   - DNS配置\n3. 最近的变更：\n   - 配置修改\n   - 服务部署\n   - 策略更新\n   - 系统升级\n\n我会提供：\n- 详细的排查步骤\n- 网络诊断方法\n- 连通性测试方案\n- 具体的解决方案\n- 网络优化建议"),
			),
		},
	), nil
}
