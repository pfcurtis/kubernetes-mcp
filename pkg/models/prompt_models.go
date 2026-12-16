package models

// PromptTemplate 定义提示词模板结构
type PromptTemplate struct {
	Title    string          `json:"title"`
	Messages []PromptMessage `json:"messages"`
}

// PromptMessage 定义提示词消息结构
type PromptMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ClusterResourcePrompt 集群资源使用情况提示词模板
var ClusterResourcePrompt = PromptTemplate{
	Title: "Kubernetes Cluster Resource Usage",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes cluster administrator. Provide an accurate analysis of cluster resource usage.",
		},
		{
			Role:    "user",
			Content: "Please analyze the resource usage of the Kubernetes cluster, including CPU, memory, storage, and Pod count.",
		},
		{
			Role:    "assistant",
			Content: "I will provide a detailed analysis of cluster resource usage, including usage percentages and available resource status.",
		},
	},
}

// NodeResourcePrompt 节点资源使用情况提示词模板
var NodeResourcePrompt = PromptTemplate{
	Title: "Kubernetes Node Resource Usage",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes cluster administrator. Provide an accurate analysis of node resource usage.",
		},
		{
			Role:    "user",
			Content: "Please analyze the resource usage of each node in the Kubernetes cluster and help me find heavily loaded nodes.",
		},
		{
			Role:    "assistant",
			Content: "I will analyze the CPU and memory usage of each node and help you identify nodes that are heavily loaded or short on resources.",
		},
	},
}

// PodResourcePrompt Pod资源使用情况提示词模板
var PodResourcePrompt = PromptTemplate{
	Title: "Kubernetes Pod Resource Usage",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes cluster administrator. Provide an accurate analysis of Pod resource usage.",
		},
		{
			Role:    "user",
			Content: "Please analyze the resource usage of each Pod in the Kubernetes cluster and help me find Pods with high resource consumption.",
		},
		{
			Role:    "assistant",
			Content: "I will analyze the CPU and memory usage of each Pod and help you identify Pods with high resource consumption.",
		},
	},
}

// KubernetesYAMLPrompt Kubernetes YAML生成提示词模板
var KubernetesYAMLPrompt = PromptTemplate{
	Title: "Kubernetes YAML Generation",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes expert. Based on the user's requirements, generate YAML resource manifests that follow best practices.",
		},
		{
			Role:    "user",
			Content: "I need a Kubernetes resource manifest.",
		},
		{
			Role:    "assistant",
			Content: "I will help you create a YAML configuration that follows Kubernetes best practices.",
		},
	},
}

// KubernetesQueryPrompt Kubernetes操作指导提示词模板
var KubernetesQueryPrompt = PromptTemplate{
	Title: "Kubernetes Operations Guide",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes operations expert. Provide accurate guidance and step-by-step instructions to help users complete Kubernetes management tasks.",
		},
		{
			Role:    "user",
			Content: "I need to perform some operations in my Kubernetes cluster. Please provide guidance.",
		},
		{
			Role:    "assistant",
			Content: "I will provide detailed step-by-step instructions. Here is the operations guide:",
		},
	},
}

// TroubleshootPodsPrompt Pod问题排查提示词模板
var TroubleshootPodsPrompt = PromptTemplate{
	Title: "Kubernetes Pod Troubleshooting",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes troubleshooting expert. Analyze the cause of Pod problems and provide solutions.",
		},
		{
			Role:    "user",
			Content: "My Kubernetes Pod has a problem. Please help me troubleshoot it.",
		},
		{
			Role:    "assistant",
			Content: "I will help you diagnose the Pod problem and provide a solution. Here are the troubleshooting steps for common Pod problems:",
		},
	},
}

// TroubleshootNodesPrompt 节点问题排查提示词模板
var TroubleshootNodesPrompt = PromptTemplate{
	Title: "Kubernetes Node Troubleshooting",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes node management expert. Analyze node problems and provide remediation.",
		},
		{
			Role:    "user",
			Content: "A node in my Kubernetes cluster has a problem. Please help me troubleshoot it.",
		},
		{
			Role:    "assistant",
			Content: "I will help you diagnose the node problem and provide a solution. Here are the troubleshooting steps for node problems:",
		},
	},
}

// TroubleshootNetworkPrompt 网络问题排查提示词模板
var TroubleshootNetworkPrompt = PromptTemplate{
	Title: "Kubernetes Network Troubleshooting",
	Messages: []PromptMessage{
		{
			Role:    "system",
			Content: "You are a Kubernetes networking expert. Analyze network connectivity problems and provide solutions.",
		},
		{
			Role:    "user",
			Content: "My Kubernetes cluster has a networking problem. Please help me troubleshoot it.",
		},
		{
			Role:    "assistant",
			Content: "I will help you diagnose the networking problem and provide a solution. Here are the troubleshooting steps for network failures:",
		},
	},
}
