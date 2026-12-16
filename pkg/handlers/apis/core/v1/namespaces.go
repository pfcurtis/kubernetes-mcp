package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	corev1 "k8s.io/api/core/v1"

	"github.com/hsn0918/kubernetes-mcp/pkg/client/kubernetes"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/base"
	"github.com/hsn0918/kubernetes-mcp/pkg/handlers/interfaces"
	"github.com/hsn0918/kubernetes-mcp/pkg/logger"
	"github.com/hsn0918/kubernetes-mcp/pkg/models"
	"github.com/hsn0918/kubernetes-mcp/pkg/utils"
)

// 定义常量
const (
	LIST_NAMESPACES = "LIST_NAMESPACES"
)

// NamespaceHandlerImpl 命名空间处理程序实现
type NamespaceHandlerImpl struct {
	base.Handler
}

// 确保实现了接口
var _ interfaces.NamespaceHandler = &NamespaceHandlerImpl{}

// NewNamespaceHandler 创建新的命名空间处理程序
func NewNamespaceHandler(client kubernetes.Client) interfaces.NamespaceHandler {
	return &NamespaceHandlerImpl{
		Handler: base.NewHandler(client, interfaces.ClusterScope, interfaces.CoreAPIGroup),
	}
}

// Handle 实现接口方法
func (h *NamespaceHandlerImpl) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 根据工具名称分派到具体的处理方法
	switch request.Method {
	case LIST_NAMESPACES:
		return h.ListNamespaces(ctx, request)
	default:
		return utils.NewErrorToolResult(fmt.Sprintf("unknown namespace method: %s", request.Method)), nil
	}
}

// Register 实现接口方法
func (h *NamespaceHandlerImpl) Register(server *server.MCPServer) {
	h.Log.Info("Registering namespace handlers",
		logger.Any("scope", h.Scope),
		logger.Any("apiGroup", h.Group),
	)

	// 注册列出命名空间工具
	server.AddTool(mcp.NewTool(LIST_NAMESPACES,
		mcp.WithDescription("Retrieve a list of all namespaces in a Kubernetes cluster. Provides detailed namespace information including status, resource quotas, and limit ranges. Useful for multi-tenant management, resource isolation, and access control. Helps understand the cluster's logical partitioning and resource allocation."),
		mcp.WithString("fieldSelector",
			mcp.Description("Kubernetes field selector for filtering namespaces by their attributes. Example: 'status.phase=Active' to show only active namespaces. Supports multiple conditions separated by commas."),
		),
		mcp.WithString("labelSelector",
			mcp.Description("Kubernetes label selector for filtering namespaces by their labels. Example: 'environment=production' to show only production namespaces. Supports multiple labels separated by commas."),
		),
		mcp.WithBoolean("showLabels",
			mcp.Description("Whether to display all labels for each namespace. When enabled, the full label list is included in the output, which helps with namespace classification and management. Defaults to false."),
			mcp.DefaultBool(false),
		),
	), h.ListNamespaces)
}

// ListNamespaces 列出所有命名空间
func (h *NamespaceHandlerImpl) ListNamespaces(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	h.Log.Info("Listing namespaces")

	// 获取所有命名空间
	namespaces := &corev1.NamespaceList{}
	err := h.Client.List(ctx, namespaces)
	if err != nil {
		h.Log.Error("Failed to list namespaces", logger.Any("error", err))
		return utils.NewErrorToolResult(fmt.Sprintf("failed to list namespaces: %v", err)), nil
	}

	// 构建命名空间信息列表
	namespaceInfos := make([]models.NamespaceInfo, 0, len(namespaces.Items))

	for _, ns := range namespaces.Items {
		// 获取命名空间状态
		status := string(ns.Status.Phase)

		// 构建命名空间信息
		nsInfo := models.NamespaceInfo{
			Name:         ns.Name,
			Status:       status,
			Labels:       ns.Labels,
			Annotations:  ns.Annotations,
			CreationTime: ns.CreationTimestamp.Time,
		}

		namespaceInfos = append(namespaceInfos, nsInfo)
	}

	// 创建完整响应
	response := models.NamespaceListResponse{
		Count:       len(namespaceInfos),
		Namespaces:  namespaceInfos,
		RetrievedAt: time.Now(),
	}

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return utils.NewErrorToolResult(fmt.Sprintf("JSON serialization failed: %v", err)), nil
	}

	h.Log.Info("Namespaces listed successfully", logger.Int("count", len(namespaces.Items)))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(jsonData),
			},
		},
	}, nil
}
