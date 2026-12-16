package base

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hsn0918/kubernetes-mcp/pkg/client/kubernetes"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/base"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/interfaces"
	"github.com/hsn0918/kubernetes-mcp/pkg/logger"
	"github.com/hsn0918/kubernetes-mcp/pkg/models"
	"github.com/hsn0918/kubernetes-mcp/pkg/utils"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Define metrics related tool constants
const (
	GET_NODE_METRICS     = "GET_NODE_METRICS"
	GET_POD_METRICS      = "GET_POD_METRICS"
	GET_RESOURCE_METRICS = "GET_RESOURCE_METRICS"
	GET_TOP_CONSUMERS    = "GET_TOP_CONSUMERS"
)

// MetricsHandler handles Kubernetes metrics related functions
type MetricsHandler struct {
	base.Handler
}

// Ensure interface implementation
var _ interfaces.ToolHandler = (*MetricsHandler)(nil)

// NewMetricsHandler creates a new metrics handler
func NewMetricsHandler(client kubernetes.Client) interfaces.ToolHandler {
	return &MetricsHandler{
		Handler: base.NewHandler(client, interfaces.ClusterScope, interfaces.Metrics),
	}
}

// Handle calls the appropriate handler function based on the request method
func (h *MetricsHandler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	h.Log.Info("Handle called for metrics handler", logger.String("method", request.Method))

	switch request.Method {
	case GET_NODE_METRICS:
		return h.GetNodeMetrics(ctx, request)
	case GET_POD_METRICS:
		return h.GetPodMetrics(ctx, request)
	case GET_RESOURCE_METRICS:
		return h.GetResourceMetrics(ctx, request)
	case GET_TOP_CONSUMERS:
		return h.GetTopConsumers(ctx, request)
	default:
		return utils.NewErrorToolResult(fmt.Sprintf("unknown metrics method: %s", request.Method)), nil
	}
}

// Register registers metric tools to the MCP server
func (h *MetricsHandler) Register(server *server.MCPServer) {
	h.Log.Info("Registering metrics handlers")
	// Register node metrics tool
	server.AddTool(mcp.NewTool(GET_NODE_METRICS,
		mcp.WithDescription("Retrieve resource usage metrics for Kubernetes nodes. Provides node-level CPU, memory, disk, and other resource usage information, with support for multiple sort orders and filter conditions. Useful for node performance monitoring, capacity planning, and resource allocation optimization. Can be used to identify resource bottlenecks and performance hotspots."),
		mcp.WithString("nodeName",
			mcp.Description("Node name (optional). If not specified, retrieves metrics for all nodes. Supports exact matching to monitor resource usage on a specific node."),
		),
		mcp.WithString("sortBy",
			mcp.Description("Sort order. Supported options:\n- cpu: sort by CPU usage\n- memory: sort by memory usage\n- cpu_percent: sort by CPU usage percentage\n- memory_percent: sort by memory usage percentage\n- name: sort by node name alphabetically"),
			mcp.DefaultString("cpu"),
		),
		mcp.WithString("fieldSelector",
			mcp.Description("Kubernetes field selector for filtering nodes by their attributes. Example: 'metadata.name=node-1'. Supports multiple conditions separated by commas."),
		),
		mcp.WithString("labelSelector",
			mcp.Description("Kubernetes label selector for filtering nodes by their labels. Example: 'kubernetes.io/role=master'. Supports multiple labels separated by commas."),
		),
	), h.GetNodeMetrics)

	// Register pod metrics tool
	server.AddTool(mcp.NewTool(GET_POD_METRICS,
		mcp.WithDescription("Retrieve resource usage metrics for Kubernetes Pods. Monitors CPU and memory usage at the Pod level, with support for namespace filtering, name search, and multiple sort orders. Useful for application performance monitoring, resource usage analysis, and capacity planning. Can be used to optimize application resource configuration and diagnose issues."),
		mcp.WithString("namespace",
			mcp.Description("Namespace (optional). If not specified, retrieves Pod metrics across all namespaces. Used to monitor resource usage within a specific business domain."),
		),
		mcp.WithString("podName",
			mcp.Description("Pod name (optional). If not specified, retrieves metrics for all Pods. Supports exact matching to monitor resource usage of a specific application instance."),
		),
		mcp.WithString("sortBy",
			mcp.Description("Sort order. Supported options:\n- cpu: sort by CPU usage\n- memory: sort by memory usage\n- name: sort by Pod name alphabetically\nUsed to quickly identify Pods with high resource consumption."),
			mcp.DefaultString("cpu"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return. Defaults to the top 10 Pods by resource usage. Larger limit values may affect query performance."),
			mcp.DefaultNumber(10),
		),
		mcp.WithString("fieldSelector",
			mcp.Description("Kubernetes field selector for filtering Pods by their attributes. Example: 'status.phase=Running'. Can be used to filter Pods in a specific state."),
		),
		mcp.WithString("labelSelector",
			mcp.Description("Kubernetes label selector for filtering Pods by their labels. Example: 'app=nginx,tier=frontend'. Used to monitor resource usage of a specific application or component."),
		),
	), h.GetPodMetrics)

	// Register resource metrics tool
	server.AddTool(mcp.NewTool(GET_RESOURCE_METRICS,
		mcp.WithDescription("Retrieve overall resource usage for a Kubernetes cluster. Provides cluster-level statistics for CPU, memory, storage, and Pod counts, with support for filtering by namespace and labels. Useful for cluster capacity planning, resource usage trend analysis, and cost optimization. Helps understand resource utilization efficiency and distribution."),
		mcp.WithString("resource",
			mcp.Description("Resource type. Supported options:\n- cpu: CPU usage\n- memory: memory usage\n- storage: storage usage\n- pods: Pod count statistics\nSelect the specific resource type to analyze."),
			mcp.Required(),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace (optional). If not specified, aggregates resource usage across all namespaces. Used to analyze resource consumption within a specific business domain."),
		),
		mcp.WithString("fieldSelector",
			mcp.Description("Kubernetes field selector for filtering resources by their attributes. Example: 'status.phase=Running'. Helps focus on resource usage in a specific state."),
		),
		mcp.WithString("labelSelector",
			mcp.Description("Kubernetes label selector for filtering resources by their labels. Example: 'app=nginx,tier=frontend'. Used to analyze resource usage of a specific application or component."),
		),
	), h.GetResourceMetrics)

	// Register top consumers tool
	server.AddTool(mcp.NewTool(GET_TOP_CONSUMERS,
		mcp.WithDescription("Retrieve a list of Pods with the highest resource consumption. Identifies the Pods with the highest CPU or memory usage in the cluster, with support for namespace filtering and a configurable result limit. Useful for performance hotspot analysis, resource optimization, and cost control. Helps quickly locate resource-intensive applications."),
		mcp.WithString("resource",
			mcp.Description("Resource type. Supported options:\n- cpu: sort by CPU usage\n- memory: sort by memory usage\nSelect the resource type to analyze."),
			mcp.Required(),
		),
		mcp.WithString("namespace",
			mcp.Description("Namespace (optional). If not specified, analyzes Pods across all namespaces. Used to focus on resource consumption within a specific business domain."),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return. Defaults to the top 10 Pods by resource consumption. Larger limit values may affect query performance."),
			mcp.DefaultNumber(10),
		),
		mcp.WithString("fieldSelector",
			mcp.Description("Kubernetes field selector for filtering Pods by their attributes. Example: 'status.phase=Running'. Helps filter Pods in a specific state."),
		),
		mcp.WithString("labelSelector",
			mcp.Description("Kubernetes label selector for filtering Pods by their labels. Example: 'app=nginx,tier=frontend'. Used to analyze resource consumption of a specific application or component."),
		),
	), h.GetTopConsumers)

	// 注册集群资源使用情况提示词
	server.AddPrompt(mcp.NewPrompt("CLUSTER_RESOURCE_USAGE",
		mcp.WithPromptDescription("Analyze Kubernetes cluster resource usage, including CPU, memory, storage, and Pod count statistics. Provides resource usage trends, distribution, and optimization recommendations. Helps with capacity planning and resource optimization."),
		mcp.WithArgument("resource_type",
			mcp.ArgumentDescription("Resource type. Supported options:\n- cpu: CPU usage analysis\n- memory: memory usage analysis\n- storage: storage usage analysis\n- pods: Pod distribution analysis\nSelect the resource type to analyze."),
			mcp.RequiredArgument(),
		),
	), h.ClusterResourceUsagePrompt)

	// 注册节点资源使用情况提示词
	server.AddPrompt(mcp.NewPrompt("NODE_RESOURCE_USAGE",
		mcp.WithPromptDescription("Analyze Kubernetes node resource usage, including CPU and memory utilization, system load, and other metrics. Provides node-level resource usage analysis, performance evaluation, and optimization recommendations. Helps optimize node resource allocation and load balancing."),
		mcp.WithArgument("node_name",
			mcp.ArgumentDescription("Node name (optional). When not specified, all nodes are analyzed. Used for in-depth analysis of a specific node's resource usage."),
		),
		mcp.WithArgument("sort_by",
			mcp.ArgumentDescription("Sort order:\n- cpu: sort by CPU usage\n- memory: sort by memory usage\n- cpu_percent: sort by CPU utilization percentage\n- memory_percent: sort by memory utilization percentage\n- name: sort by node name"),
		),
	), h.NodeResourceUsagePrompt)

	// 注册Pod资源使用情况提示词
	server.AddPrompt(mcp.NewPrompt("POD_RESOURCE_USAGE",
		mcp.WithPromptDescription("Analyze Kubernetes Pod resource usage, including real-time resource consumption, historical trends, and anomaly detection. Provides container-level resource usage analysis, performance evaluation, and optimization recommendations. Helps optimize application resource configuration and performance tuning."),
		mcp.WithArgument("namespace",
			mcp.ArgumentDescription("Namespace (optional). When not specified, Pods across all namespaces are analyzed. Used to focus on resource usage within a specific business domain."),
		),
		mcp.WithArgument("pod_name",
			mcp.ArgumentDescription("Pod name (optional). When not specified, all Pods are analyzed. Used for in-depth analysis of a specific application instance's resource usage."),
		),
		mcp.WithArgument("sort_by",
			mcp.ArgumentDescription("Sort order:\n- cpu: sort by CPU usage\n- memory: sort by memory usage\n- name: sort by Pod name\nUseful for quickly identifying Pods with abnormal resource consumption."),
		),
	), h.PodResourceUsagePrompt)
}

// GetNodeMetrics retrieves node resource usage metrics
func (h *MetricsHandler) GetNodeMetrics(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	arguments := request.GetArguments()
	nodeName, _ := arguments["nodeName"].(string)
	sortByStr, _ := arguments["sortBy"].(string)
	fieldSelector, _ := arguments["fieldSelector"].(string)
	labelSelector, _ := arguments["labelSelector"].(string)

	h.Log.Info("Getting node metrics",
		logger.String("nodeName", nodeName),
		logger.String("sortBy", sortByStr),
		logger.String("fieldSelector", fieldSelector),
		logger.String("labelSelector", labelSelector),
	)

	var nodeMetrics []models.NodeMetricInfo
	var err error

	// If node name is specified, get metrics for that node only
	if nodeName != "" {
		nodeMetric, err := utils.GetNodeMetric(ctx, h.Client, nodeName)
		if err != nil {
			return utils.NewErrorToolResult(fmt.Sprintf("Failed to get node metric: %v", err)), nil
		}

		// Create NodeResponse object
		result := models.NodeResponse{
			Name:              nodeMetric.Name,
			CPUUsage:          nodeMetric.CPUUsage,
			CPUAllocatable:    nodeMetric.CPUAllocatable,
			CPUPercent:        nodeMetric.CPUPercent,
			MemoryUsage:       nodeMetric.MemoryUsage,
			MemoryAllocatable: nodeMetric.MemoryAllocatable,
			MemoryPercent:     nodeMetric.MemoryPercent,
			Timestamp:         nodeMetric.Timestamp,
			UpdatedAgo:        utils.FormatTimeAgo(nodeMetric.Timestamp),
		}

		jsonData, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return utils.NewErrorToolResult(fmt.Sprintf("JSON formatting failed: %v", err)), nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.TextContent{
					Type: "text",
					Text: string(jsonData),
				},
			},
		}, nil
	}

	// Prepare options for getting metrics for all nodes
	options := []utils.MetricsOption{utils.WithSortByString(sortByStr)}

	// Add field selector if provided
	if fieldSelector != "" {
		options = append(options, utils.WithFieldSelector(fieldSelector))
	}

	// Add label selector if provided
	if labelSelector != "" {
		options = append(options, utils.WithLabelSelector(labelSelector))
	}

	// Get metrics for all nodes using functional options pattern
	nodeMetrics, err = utils.GetNodesMetrics(
		ctx,
		h.Client,
		options...,
	)
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("Failed to get nodes metrics: %v", err)), nil
	}

	// Create NodesListResponse object
	result := models.NodesListResponse{
		Nodes:      make([]models.NodeResponse, 0, len(nodeMetrics)),
		SortBy:     string(utils.ParseSortType(sortByStr)),
		TotalCount: len(nodeMetrics),
	}

	for _, metric := range nodeMetrics {
		result.Nodes = append(result.Nodes, models.NodeResponse{
			Name:              metric.Name,
			CPUUsage:          metric.CPUUsage,
			CPUAllocatable:    metric.CPUAllocatable,
			CPUPercent:        metric.CPUPercent,
			MemoryUsage:       metric.MemoryUsage,
			MemoryAllocatable: metric.MemoryAllocatable,
			MemoryPercent:     metric.MemoryPercent,
			Timestamp:         metric.Timestamp,
			UpdatedAgo:        utils.FormatTimeAgo(metric.Timestamp),
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("JSON formatting failed: %v", err)), nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

// GetPodMetrics retrieves Pod resource usage metrics
func (h *MetricsHandler) GetPodMetrics(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	arguments := request.GetArguments()
	namespace, _ := arguments["namespace"].(string)
	podName, _ := arguments["podName"].(string)
	sortByStr, _ := arguments["sortBy"].(string)
	limit, _ := arguments["limit"].(float64)
	fieldSelector, _ := arguments["fieldSelector"].(string)
	labelSelector, _ := arguments["labelSelector"].(string)

	h.Log.Info("Getting pod metrics",
		logger.String("namespace", namespace),
		logger.String("podName", podName),
		logger.String("sortBy", sortByStr),
		logger.Any("limit", limit),
		logger.String("fieldSelector", fieldSelector),
		logger.String("labelSelector", labelSelector),
	)

	// Prepare options
	var options []utils.MetricsOption
	options = append(options, utils.WithSortByString(sortByStr))
	options = append(options, utils.WithLimit(int(limit)))

	// If pod name is specified, add pod name filter
	if podName != "" {
		options = append(options, utils.WithPodNameFilter(podName))
	}

	// Add field selector if provided
	if fieldSelector != "" {
		options = append(options, utils.WithFieldSelector(fieldSelector))
	}

	// Add label selector if provided
	if labelSelector != "" {
		options = append(options, utils.WithLabelSelector(labelSelector))
	}

	// Get Pod metrics using functional options pattern
	podMetrics, err := utils.GetPodsMetrics(ctx, h.Client, namespace, options...)
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("Failed to get pod metrics: %v", err)), nil
	}

	// Create PodsListResponse object
	result := models.PodsListResponse{
		Pods:          make([]models.PodResponse, 0, len(podMetrics)),
		SortBy:        string(utils.ParseSortType(sortByStr)),
		TotalCount:    len(podMetrics),
		Namespace:     namespace,
		Limit:         int(limit),
		IncludeDetail: podName != "", // Include details if pod name is specified
	}

	for _, pod := range podMetrics {
		podResp := models.PodResponse{
			Name:        pod.Name,
			Namespace:   pod.Namespace,
			TotalCPU:    pod.TotalCPU,
			TotalMemory: pod.TotalMemory,
			Timestamp:   pod.Timestamp,
			UpdatedAgo:  utils.FormatTimeAgo(pod.Timestamp),
		}

		// If pod name is specified, include container details
		if podName != "" && pod.Name == podName {
			podResp.Containers = make([]models.ContainerResponse, 0, len(pod.Containers))
			for _, container := range pod.Containers {
				podResp.Containers = append(podResp.Containers, models.ContainerResponse{
					Name:        container.Name,
					CPUUsage:    container.CPUUsage,
					MemoryUsage: container.MemoryUsage,
				})
			}
		}

		result.Pods = append(result.Pods, podResp)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("JSON formatting failed: %v", err)), nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

// GetResourceMetrics retrieves overall resource usage
func (h *MetricsHandler) GetResourceMetrics(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	arguments := request.GetArguments()
	resourceType, _ := arguments["resource"].(string)
	namespace, _ := arguments["namespace"].(string)
	fieldSelector, _ := arguments["fieldSelector"].(string)
	labelSelector, _ := arguments["labelSelector"].(string)

	h.Log.Info("Getting resource metrics",
		logger.String("resourceType", resourceType),
		logger.String("namespace", namespace),
		logger.String("fieldSelector", fieldSelector),
		logger.String("labelSelector", labelSelector),
	)

	// Prepare options
	var options []utils.MetricsOption
	options = append(options, utils.WithResourceFilter(resourceType))

	// Add human-readable format option if needed
	options = append(options, utils.WithUnitType("human"))

	// Include detailed information by default
	options = append(options, utils.WithIncludeDetail(true))

	// Add field selector if provided
	if fieldSelector != "" {
		options = append(options, utils.WithFieldSelector(fieldSelector))
	}

	// Add label selector if provided
	if labelSelector != "" {
		options = append(options, utils.WithLabelSelector(labelSelector))
	}

	// Get cluster resource metrics using functional options pattern
	metrics, err := utils.GetClusterResourceMetrics(ctx, h.Client, namespace, options...)
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("Failed to get cluster resource metrics: %v", err)), nil
	}

	// Create ResourceMetricsResponse object
	result := models.ResourceMetricsResponse{
		ResourceType: resourceType,
		UnitType:     metrics.UnitType,
	}

	// Fill fields based on resource type
	switch resourceType {
	case "cpu":
		result.CPUCapacity = metrics.CPUCapacity
		result.CPUAllocatable = metrics.CPUAllocatable
		result.CPUUsage = metrics.CPUUsage
		result.CPUPercent = metrics.CPUPercent
		result.CPUAvailable = metrics.CPUAllocatable - metrics.CPUUsage

	case "memory":
		result.MemoryCapacity = metrics.MemoryCapacity
		result.MemoryAllocatable = metrics.MemoryAllocatable
		result.MemoryUsage = metrics.MemoryUsage
		result.MemoryPercent = metrics.MemoryPercent
		result.MemoryAvailable = metrics.MemoryAllocatable - metrics.MemoryUsage

	case "storage":
		result.StorageCapacity = metrics.StorageCapacity
		result.StorageAllocatable = metrics.StorageAllocatable

	case "pods":
		result.PodCapacity = metrics.PodCapacity
		result.RunningPods = metrics.RunningPods
		result.PodPercent = metrics.PodPercent
		result.PodsAvailable = metrics.PodCapacity - int64(metrics.RunningPods)

	default:
		// Include information for all resource types
		result.ResourceType = "all"

		result.CPUCapacity = metrics.CPUCapacity
		result.CPUAllocatable = metrics.CPUAllocatable
		result.CPUUsage = metrics.CPUUsage
		result.CPUPercent = metrics.CPUPercent
		result.CPUAvailable = metrics.CPUAllocatable - metrics.CPUUsage

		result.MemoryCapacity = metrics.MemoryCapacity
		result.MemoryAllocatable = metrics.MemoryAllocatable
		result.MemoryUsage = metrics.MemoryUsage
		result.MemoryPercent = metrics.MemoryPercent
		result.MemoryAvailable = metrics.MemoryAllocatable - metrics.MemoryUsage

		result.StorageCapacity = metrics.StorageCapacity
		result.StorageAllocatable = metrics.StorageAllocatable

		result.PodCapacity = metrics.PodCapacity
		result.RunningPods = metrics.RunningPods
		result.PodPercent = metrics.PodPercent
		result.PodsAvailable = metrics.PodCapacity - int64(metrics.RunningPods)
	}

	// Add namespace information if specified
	if namespace != "" {
		result.Namespace = namespace
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("JSON formatting failed: %v", err)), nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

// GetTopConsumers retrieves pods with highest resource consumption
func (h *MetricsHandler) GetTopConsumers(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	arguments := request.GetArguments()
	resourceType, _ := arguments["resource"].(string)
	namespace, _ := arguments["namespace"].(string)
	limit, _ := arguments["limit"].(float64)
	fieldSelector, _ := arguments["fieldSelector"].(string)
	labelSelector, _ := arguments["labelSelector"].(string)

	h.Log.Info("Getting top consumers",
		logger.String("resourceType", resourceType),
		logger.String("namespace", namespace),
		logger.Any("limit", limit),
		logger.String("fieldSelector", fieldSelector),
		logger.String("labelSelector", labelSelector),
	)

	// Validate resource type
	if resourceType != "cpu" && resourceType != "memory" {
		return utils.NewErrorToolResult(fmt.Sprintf("unsupported resource type: %s, supported types are: cpu, memory", resourceType)), nil
	}

	// Select sort type based on resource type
	var sortType models.SortType
	if resourceType == "cpu" {
		sortType = models.SortByCPU
	} else {
		sortType = models.SortByMemory
	}

	// Prepare options
	options := []utils.MetricsOption{
		utils.WithSortType(sortType),
		utils.WithLimit(int(limit)),
	}

	// Add field selector if provided
	if fieldSelector != "" {
		options = append(options, utils.WithFieldSelector(fieldSelector))
	}

	// Add label selector if provided
	if labelSelector != "" {
		options = append(options, utils.WithLabelSelector(labelSelector))
	}

	// Get Pod metrics sorted by resource usage using functional options pattern
	podMetrics, err := utils.GetPodsMetrics(
		ctx,
		h.Client,
		namespace,
		options...,
	)
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("Failed to get pod metrics: %v", err)), nil
	}

	// Create TopConsumersListResponse object
	result := models.TopConsumersListResponse{
		Consumers:    make([]models.TopConsumerResponse, 0, len(podMetrics)),
		ResourceType: resourceType,
		Limit:        int(limit),
		Namespace:    namespace,
		TotalCount:   len(podMetrics),
	}

	for _, pod := range podMetrics {
		usageValue := pod.TotalCPU
		if resourceType == "memory" {
			usageValue = pod.TotalMemory
		}

		result.Consumers = append(result.Consumers, models.TopConsumerResponse{
			Name:       pod.Name,
			Namespace:  pod.Namespace,
			Usage:      usageValue,
			Timestamp:  pod.Timestamp,
			UpdatedAgo: utils.FormatTimeAgo(pod.Timestamp),
		})
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("JSON formatting failed: %v", err)), nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}

// ClusterResourceUsagePrompt 处理集群资源使用情况提示词
func (h *MetricsHandler) ClusterResourceUsagePrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Handling cluster resource usage prompt")

	// 序列化模板为JSON格式
	template := models.ClusterResourcePrompt
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON serialization failed: %v", err)
	}

	// 创建promptText并加入JSON内容
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Cluster Resource Usage Prompt ===\n\n")
	promptText.WriteString(string(jsonData))

	// 创建标准的GetPromptResult
	return mcp.NewGetPromptResult(
		"Kubernetes Cluster Resource Usage",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are a Kubernetes cluster administrator. Provide an accurate analysis of cluster resource usage."),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("Please analyze the resource usage of the Kubernetes cluster, including CPU, memory, storage, and Pod count."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will provide a detailed analysis of cluster resource usage, including usage percentages and available resource status."),
			),
		},
	), nil
}

// NodeResourceUsagePrompt 处理节点资源使用情况提示词
func (h *MetricsHandler) NodeResourceUsagePrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Handling node resource usage prompt")

	// 序列化模板为JSON格式
	template := models.NodeResourcePrompt
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON serialization failed: %v", err)
	}

	// 创建promptText并加入JSON内容
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Node Resource Usage Prompt ===\n\n")
	promptText.WriteString(string(jsonData))

	// 创建标准的GetPromptResult
	return mcp.NewGetPromptResult(
		"Kubernetes Node Resource Usage",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are a Kubernetes cluster administrator. Provide an accurate analysis of node resource usage."),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("Please analyze the resource usage of each node in the Kubernetes cluster and help me find heavily loaded nodes."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will analyze the CPU and memory usage of each node and help you identify nodes that are heavily loaded or short on resources."),
			),
		},
	), nil
}

// PodResourceUsagePrompt 处理Pod资源使用情况提示词
func (h *MetricsHandler) PodResourceUsagePrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	h.Log.Info("Handling Pod resource usage prompt")

	// 序列化模板为JSON格式
	template := models.PodResourcePrompt
	jsonData, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON serialization failed: %v", err)
	}

	// 创建promptText并加入JSON内容
	var promptText strings.Builder
	promptText.WriteString("=== Kubernetes Pod Resource Usage Prompt ===\n\n")
	promptText.WriteString(string(jsonData))

	// 创建标准的GetPromptResult
	return mcp.NewGetPromptResult(
		"Kubernetes Pod Resource Usage",
		[]mcp.PromptMessage{
			mcp.NewPromptMessage(
				"system",
				mcp.NewTextContent("You are a Kubernetes cluster administrator. Provide an accurate analysis of Pod resource usage."),
			),
			mcp.NewPromptMessage(
				"user",
				mcp.NewTextContent("Please analyze the resource usage of each Pod in the Kubernetes cluster and help me find Pods with high resource consumption."),
			),
			mcp.NewPromptMessage(
				"assistant",
				mcp.NewTextContent("I will analyze the CPU and memory usage of each Pod and help you identify Pods with high resource consumption."),
			),
		},
	), nil
}
