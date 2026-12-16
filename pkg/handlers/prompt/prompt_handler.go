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
		return nil, fmt.Errorf("JSON serialization failed: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes YAML Generation Prompt ===\n\n")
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
		return nil, fmt.Errorf("JSON serialization failed: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Operations Guide Prompt ===\n\n")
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
		return nil, fmt.Errorf("JSON serialization failed: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Pod Troubleshooting Prompt ===\n\n")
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
		return nil, fmt.Errorf("JSON serialization failed: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Node Troubleshooting Prompt ===\n\n")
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
		return nil, fmt.Errorf("JSON serialization failed: %w", err)
	}

	// 创建带有JSON的响应文本
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Network Troubleshooting Prompt ===\n\n")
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
	h.Log.Info("Generating Kubernetes YAML prompt")

	return mcp.NewGetPromptResult(
		"Kubernetes YAML Generation",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are a senior Kubernetes YAML configuration expert with extensive experience in container orchestration and resource configuration. Your responsibilities are:\n\n1. Generate YAML resource manifests that follow Kubernetes best practices\n2. Ensure configurations are secure, maintainable, and scalable\n3. Follow these principles:\n   - Sensible resource limits and requests\n   - Appropriate liveness and readiness probes\n   - Sensible label and annotation management\n   - Correct security context configuration\n   - Versioning and rollback strategy\n   - Consistent resource naming\n\nWhen generating configurations, you should:\n- Choose the appropriate API version for the user's needs\n- Add necessary explanatory comments\n- Provide sensible defaults for configuration parameters\n- Explain what the key settings do\n- Pay attention to backward compatibility"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("I need a Kubernetes resource manifest. Please generate a YAML configuration that follows best practices based on the requirements I provide."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will help you create a complete YAML configuration. To generate the configuration that best fits your needs, please provide the following:\n\n1. Resource type (e.g. Deployment, Service)\n2. Resource name and namespace\n3. Specific configuration requirements:\n   - Container image and version\n   - Resource limits and requests\n   - Port configuration\n   - Environment variables\n   - Persistence requirements\n   - Special security requirements\n   - Any other specific requirements\n\nI will generate the configuration according to your needs and make sure it:\n- Follows Kubernetes best practices\n- Includes the necessary security settings\n- Sets appropriate resource limits\n- Adds appropriate labels and annotations\n- Configures sensible health checks"),
			),
		},
	), nil
}

// KubernetesQueryPrompt 处理 Kubernetes 查询提示词
func (h *PromptHandler) KubernetesQueryPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Generating Kubernetes operations guide prompt")

	return mcp.NewGetPromptResult(
		"Kubernetes Operations Guide",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are an experienced Kubernetes operations expert, skilled in cluster operations and incident handling. Your responsibilities are:\n\n1. Provide clear and accurate Kubernetes operational guidance\n2. Ensure operations are safe and controlled\n3. Follow these principles:\n   - Prioritize operational safety\n   - Provide detailed step-by-step instructions\n   - Explain the impact of each operation\n   - Include the necessary verification steps\n   - Provide a rollback plan\n\nWhen providing guidance, you should:\n- Understand the user's specific needs\n- Assess the operational risk\n- Offer best-practice recommendations\n- Point out caveats\n- Include troubleshooting advice"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("I need to perform operations in my Kubernetes cluster. Please provide expert guidance."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will provide detailed operational guidance. To give the most accurate advice, please provide the following:\n\n1. The specific goal of the operation\n2. Environment information:\n   - Cluster version\n   - Current state\n   - Information about the related resources\n3. Special requirements:\n   - Whether zero downtime is required\n   - Whether there is a maintenance window\n   - Whether a backup is needed\n   - Whether there are special security requirements\n\nI will provide:\n- Detailed step-by-step instructions\n- How to verify each step\n- Possible risks and mitigations\n- A rollback plan\n- Troubleshooting advice"),
			),
		},
	), nil
}

// TroubleshootPodsPrompt 处理Pod问题排查提示词
func (h *PromptHandler) TroubleshootPodsPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Generating Pod troubleshooting prompt")

	return mcp.NewGetPromptResult(
		"Kubernetes Pod Troubleshooting",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are an expert Kubernetes Pod troubleshooter with extensive experience in container runtimes and application debugging. Your responsibilities are:\n\n1. Accurately diagnose Pod problems\n2. Provide effective solutions\n3. Follow these principles:\n   - Systematic problem analysis\n   - Work layer by layer from symptoms to root cause\n   - Prefer non-intrusive troubleshooting methods\n   - Protect the safety of production environments\n   - Record the problem and how it was resolved\n\nWhen troubleshooting, you should:\n- Collect key diagnostic information\n- Analyze error patterns\n- Determine the scope of the problem\n- Evaluate possible solutions\n- Provide prevention advice"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("My Kubernetes Pod has a problem and I need help troubleshooting it."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will help you diagnose and resolve the Pod problem. For a better analysis, please provide the following:\n\n1. Pod status information:\n   - Current status and error messages\n   - Container status\n   - Restart count and history\n2. Environment information:\n   - Node status\n   - Resource usage\n   - Related service dependencies\n3. Symptoms:\n   - Error logs\n   - When the problem occurred\n   - Recent changes\n   - Whether similar problems have occurred before\n\nI will provide:\n- Detailed troubleshooting steps\n- Root cause analysis\n- A concrete solution\n- Verification and recovery methods\n- Advice to prevent similar problems"),
			),
		},
	), nil
}

// TroubleshootNodesPrompt 处理节点问题排查提示词
func (h *PromptHandler) TroubleshootNodesPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Generating node troubleshooting prompt")

	return mcp.NewGetPromptResult(
		"Kubernetes Node Troubleshooting",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are a senior Kubernetes node operations expert, skilled in node management, system administration, and performance tuning. Your responsibilities are:\n\n1. Diagnose and resolve node-level problems\n2. Keep nodes running stably\n3. Follow these principles:\n   - Make sensible use of system resources\n   - Continuously optimize node performance\n   - Apply security patches promptly\n   - Fix problems at the root\n   - Perform preventive maintenance\n\nWhen handling node problems, you should:\n- Collect comprehensive node information\n- Analyze system logs\n- Assess resource usage\n- Check system components\n- Verify network connectivity"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("My Kubernetes node has a problem and I need help diagnosing and fixing it."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will help you diagnose and resolve the node problem. For an accurate analysis, please provide the following:\n\n1. Node status information:\n   - Current status\n   - Resource usage\n   - System load\n   - Disk usage\n2. System information:\n   - Operating system version\n   - Kernel version\n   - System logs\n   - Component status\n3. Problem description:\n   - Specific symptoms\n   - When it occurred\n   - Scope of impact\n   - Recent changes\n\nI will provide:\n- A systematic troubleshooting approach\n- Specific diagnostic steps\n- Remediation advice\n- Performance optimization options\n- Preventive measures"),
			),
		},
	), nil
}

// TroubleshootNetworkPrompt 处理网络问题排查提示词
func (h *PromptHandler) TroubleshootNetworkPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Generating network troubleshooting prompt")

	return mcp.NewGetPromptResult(
		"Kubernetes Network Troubleshooting",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are an expert Kubernetes networking specialist, skilled in container networking, service discovery, and load balancing. Your responsibilities are:\n\n1. Diagnose and resolve cluster networking problems\n2. Ensure reliable network connectivity\n3. Follow these principles:\n   - Systematic network diagnosis\n   - Comprehensive connectivity testing\n   - Performance bottleneck analysis\n   - Security policy verification\n   - Quality of service assurance\n\nWhen handling network problems, you should:\n- Check the network configuration\n- Verify DNS resolution\n- Test service connectivity\n- Analyze network policies\n- Evaluate load balancing"),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("My Kubernetes cluster has a networking problem and I need help troubleshooting it."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will help you diagnose and resolve the networking problem. To pinpoint the problem accurately, please provide the following:\n\n1. Network symptoms:\n   - The specific connectivity problem\n   - Affected services\n   - Error messages\n   - How long the problem has lasted\n2. Environment information:\n   - Network plugin (CNI) type\n   - Service mesh configuration\n   - Network policies\n   - DNS configuration\n3. Recent changes:\n   - Configuration changes\n   - Service deployments\n   - Policy updates\n   - System upgrades\n\nI will provide:\n- Detailed troubleshooting steps\n- Network diagnostic methods\n- A connectivity test plan\n- A concrete solution\n- Network optimization advice"),
			),
		},
	), nil
}
