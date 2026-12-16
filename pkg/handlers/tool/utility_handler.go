package tool

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/hsn0918/kubernetes-mcp/pkg/client/kubernetes"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/base"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/interfaces"
	"github.com/hsn0918/kubernetes-mcp/pkg/utils"
)

// 定义工具常量
const (
	// 通用工具方法
	GET_CURRENT_TIME  = "GET_CURRENT_TIME"
	GET_CLUSTER_INFO  = "GET_CLUSTER_INFO"
	GET_API_RESOURCES = "GET_API_RESOURCES"
	SEARCH_RESOURCES  = "SEARCH_RESOURCES"
	EXPLAIN_RESOURCE  = "EXPLAIN_RESOURCE"
	APPLY_MANIFEST    = "APPLY_MANIFEST"
	VALIDATE_MANIFEST = "VALIDATE_MANIFEST"
	DIFF_MANIFEST     = "DIFF_MANIFEST"
	GET_EVENTS        = "GET_EVENTS"
)

// UtilityHandler 提供通用工具功能
type UtilityHandler struct {
	base.Handler
}

// 确保实现了接口
var _ interfaces.ToolHandler = (*UtilityHandler)(nil)

// NewUtilityHandler 创建新的通用工具处理程序
func NewUtilityHandler(client kubernetes.Client) interfaces.ToolHandler {
	return &UtilityHandler{
		Handler: base.NewHandler(client, interfaces.ClusterScope, interfaces.Tool),
	}
}

// Register 注册通用工具方法
func (h *UtilityHandler) Register(server *server.MCPServer) {
	h.Log.Info("Registering utility handlers")
	// 获取当前时间工具
	server.AddTool(mcp.NewTool(GET_CURRENT_TIME,
		mcp.WithDescription("Get the current system time. Used to synchronize cluster operation timestamps and ensure accurate operation records. Commonly used for logging and resource creation time stamping. Returns time in RFC3339 standard format."),
	), h.GetCurrentTime)
	// 获取集群信息工具
	server.AddTool(mcp.NewTool(GET_CLUSTER_INFO,
		mcp.WithDescription("Retrieve detailed information about the Kubernetes cluster. Includes core information such as cluster version, node count, namespace list, and API Server address. Useful for cluster health checks, version compatibility validation, and cluster resource overviews. It is recommended to check cluster status before performing critical operations."),
	), h.GetClusterInfo)

	// 获取API资源工具
	server.AddTool(mcp.NewTool(GET_API_RESOURCES,
		mcp.WithDescription("Retrieve the list of available API resources in the cluster. Optionally filter by API group. Returns resource version, kind, namespace support, and other information. Useful for permission checks before resource operations, API version validation, and custom resource discovery. Note: some resources may require specific access permissions."),
		mcp.WithString("group",
			mcp.Description("API group name, e.g. 'apps', 'batch'. Leave empty to return resources from all API groups."),
		),
	), h.GetAPIResources)

	// 搜索资源工具
	server.AddTool(mcp.NewTool(SEARCH_RESOURCES,
		mcp.WithDescription("Cross-cluster resource search tool. Supports fuzzy matching by name, labels, and annotations. The search scope (namespace) and resource types can be specified. Useful for resource location, dependency analysis, and status checks. Supports wildcard matching, e.g. 'app=nginx-*'. Note: large-scale searches may impact performance."),
		mcp.WithString("query",
			mcp.Description("Search query. Supported formats:\n- Name match: 'name=nginx'\n- Label match: 'label=app:nginx'\n- Annotation match: 'annotation=deployment.kubernetes.io/revision:1'\nSupports wildcards: '*'"),
			mcp.Required(),
		),
		mcp.WithString("namespaces",
			mcp.Description("Comma-separated list of namespaces to search. Example: 'default,kube-system'. Leave empty to search all namespaces."),
		),
		mcp.WithString("kinds",
			mcp.Description("Comma-separated list of resource kinds to search. Example: 'pods,deployments'. Leave empty to search all kinds. Specifying kinds is recommended for better search performance."),
		),
		mcp.WithBoolean("matchLabels",
			mcp.Description("Whether to match against labels. When enabled, all labels on each resource are checked. May increase search time."),
			mcp.DefaultBool(true),
		),
		mcp.WithBoolean("matchAnnotations",
			mcp.Description("Whether to match against annotations. When enabled, all annotations on each resource are checked. May increase search time."),
			mcp.DefaultBool(true),
		),
	), h.SearchResources)

	// 解释资源结构工具
	server.AddTool(mcp.NewTool(EXPLAIN_RESOURCE,
		mcp.WithDescription("Explain the structure of a Kubernetes resource. Provides detailed descriptions of the resource definition including field meanings, types, and whether they are required. Supports recursive explanation of nested fields. Useful for writing resource configurations, field validation, and API compatibility checks. Can be used to learn and understand the Kubernetes API structure."),
		mcp.WithString("kind",
			mcp.Description("Resource kind, e.g. 'Pod', 'Deployment', 'Service'. Case-sensitive."),
			mcp.Required(),
		),
		mcp.WithString("apiVersion",
			mcp.Description("API version, e.g. 'v1', 'apps/v1', 'networking.k8s.io/v1'. Must match the specified kind."),
			mcp.Required(),
		),
		mcp.WithString("field",
			mcp.Description("Specific field path to explain, using dot notation. Example: 'spec.containers', 'spec.template.spec'. Leave empty to explain the entire resource structure."),
		),
		mcp.WithBoolean("recursive",
			mcp.Description("Whether to recursively explain fields. When enabled, detailed information for all sub-fields is displayed. May produce a large amount of output."),
			mcp.DefaultBool(false),
		),
	), h.ExplainResource)

	// 应用清单工具
	server.AddTool(mcp.NewTool(APPLY_MANIFEST,
		mcp.WithDescription("Apply a Kubernetes resource manifest. Supports create and update operations using the declarative API. Can process single or multiple resource manifests. Supports dry-run mode for pre-flight checks. Uses server-side apply to ensure safe multi-party collaboration. Useful for resource deployment, configuration updates, and state management."),
		mcp.WithString("yaml",
			mcp.Description("Resource manifest in YAML format. Supports multi-document syntax (separated by '---'). Must be a valid Kubernetes resource definition."),
			mcp.Required(),
		),
		mcp.WithBoolean("dryRun",
			mcp.Description("Whether to perform a dry run. When enabled, only validates and simulates execution without modifying the cluster state. Recommended before performing important operations."),
			mcp.DefaultBool(false),
		),
		mcp.WithString("fieldManager",
			mcp.Description("Field manager name, used to track field ownership. Important when multiple parties manage the same resource. It is recommended to use a meaningful name for traceability."),
			mcp.DefaultString("kubernetes-mcp"),
		),
	), h.ApplyManifest)

	// 验证清单工具
	server.AddTool(mcp.NewTool(VALIDATE_MANIFEST,
		mcp.WithDescription("Validate the correctness of a Kubernetes resource manifest. Checks include syntax correctness, required fields, field types, and API version compatibility. Supports validating single or multiple resource manifests. Useful for pre-deployment configuration checks and quality control in CI/CD pipelines. Catches configuration errors early to prevent deployment failures."),
		mcp.WithString("yaml",
			mcp.Description("Resource manifest in YAML format to validate. Supports multi-document syntax. Full structural and semantic validation will be performed."),
			mcp.Required(),
		),
	), h.ValidateManifest)

	// 比较清单工具
	server.AddTool(mcp.NewTool(DIFF_MANIFEST,
		mcp.WithDescription("Compare a manifest against the existing resource in the cluster. Displays detailed field-level differences including added, modified, and removed configuration. Supports comparing complex nested structures. Useful for impact analysis before configuration updates, change auditing, and configuration drift detection. Helps understand the scope of changes and potential impact."),
		mcp.WithString("yaml",
			mcp.Description("Resource manifest in YAML format to compare. Will be compared against the same-named resource in the cluster. Must include the resource name and namespace."),
			mcp.Required(),
		),
	), h.DiffManifest)

	// 获取事件工具
	server.AddTool(mcp.NewTool(GET_EVENTS,
		mcp.WithDescription("Retrieve events related to a specific resource. Includes warnings, errors, status changes, and other events. Supports filtering by time range and event type. Useful for issue diagnosis, status monitoring, and change tracking. Helps understand the lifecycle and runtime state of a resource. Note: events are retained for a limited time by default."),
		mcp.WithString("kind",
			mcp.Description("Resource kind, e.g. 'Pod', 'Deployment'. Must be a resource kind that exists in the cluster."),
			mcp.Required(),
		),
		mcp.WithString("apiVersion",
			mcp.Description("API version, must match the resource kind. E.g. 'v1', 'apps/v1'."),
			mcp.Required(),
		),
		mcp.WithString("name",
			mcp.Description("Resource name. Case-sensitive; must be an existing resource in the target namespace."),
			mcp.Required(),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace where the resource resides. This parameter is ignored if the resource kind is cluster-scoped."),
			mcp.DefaultString("default"),
		),
	), h.GetEvents)
}

// Handle 实现接口方法
func (h *UtilityHandler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 根据工具名称分派到具体的处理方法
	switch request.Method {
	case GET_CLUSTER_INFO:
		return h.GetClusterInfo(ctx, request)
	case GET_API_RESOURCES:
		return h.GetAPIResources(ctx, request)
	case SEARCH_RESOURCES:
		return h.SearchResources(ctx, request)
	case EXPLAIN_RESOURCE:
		return h.ExplainResource(ctx, request)
	case APPLY_MANIFEST:
		return h.ApplyManifest(ctx, request)
	case VALIDATE_MANIFEST:
		return h.ValidateManifest(ctx, request)
	case DIFF_MANIFEST:
		return h.DiffManifest(ctx, request)
	case GET_EVENTS:
		return h.GetEvents(ctx, request)
	default:
		return utils.NewErrorToolResult(fmt.Sprintf("unknown utility method: %s", request.Method)), nil
	}
}
