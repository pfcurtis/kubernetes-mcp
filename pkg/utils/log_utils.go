package utils

import (
	"github.com/hsn0918/kubernetes-mcp/pkg/models"
)

// DefaultLogPattern 返回默认的日志分析模式
func DefaultLogPattern() models.LogPattern {
	return models.LogPattern{
		ErrorPattern:        `(?i)(error|exception|failed|failure|fatal|panic|crash|timeout|refused|denied|rejected)`,
		WarningPattern:      `(?i)(warn|warning|caution|attention)`,
		InfoPattern:         `(?i)(info|information|notice)`,
		LevelPattern:        `(?i)(debug|info|warn|error|fatal|trace)`,
		ResponseTimePattern: `(?i)(took|elapsed|duration|latency|response time)[\s:=]+(\d+)(?:ms|milliseconds)?`,
		StatusCodePattern:   `(?i)(status|code|http)[:\s=]+(\d{3})`,
		UserAgentPattern:    `(?i)(?:user-agent|browser)[:\s="']+([^"'\s]+\s[^"'\n]{3,40})`,
		ResourcePattern:     `(?i)(cpu|memory|mem)[:\s=]+(\d+\.?\d*)(%|Mi|m|MB)?`,
		TimestampPattern:    `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z`,
	}
}

// DefaultTimeCategories 返回默认的响应时间分类
func DefaultTimeCategories() []models.TimeCategory {
	return []models.TimeCategory{
		{Name: "Fast (<100ms)", Threshold: 100},
		{Name: "Normal (100-500ms)", Threshold: 500},
		{Name: "Slow (500-1000ms)", Threshold: 1000},
		{Name: "Very slow (>1000ms)", Threshold: -1}, // -1 means no upper bound
	}
}

// DefaultStatusCodeGroups 返回默认的HTTP状态码分组
func DefaultStatusCodeGroups() []models.StatusCodeGroup {
	return []models.StatusCodeGroup{
		{Name: "2xx (Success)", Start: 200, End: 299},
		{Name: "3xx (Redirect)", Start: 300, End: 399},
		{Name: "4xx (Client error)", Start: 400, End: 499},
		{Name: "5xx (Server error)", Start: 500, End: 599},
		{Name: "Other", Start: 0, End: 999}, // catch all other status codes
	}
}
