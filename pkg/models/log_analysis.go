package models

import (
	"time"
)

// LogAnalysisResult 存储日志分析结果
type LogAnalysisResult struct {
	ErrorCount         int
	WarningCount       int
	InfoCount          int // info log count
	TimeRange          [2]time.Time
	TopErrors          map[string]int
	TopPatterns        map[string]int
	ErrorDistribution  map[string]int
	TimeBased          map[string]int
	LogLevels          map[string]int   // counts per log level
	ResponseTimes      []int            // recorded response times (ms)
	ResponseTimeStats  map[string]int   // response time distribution
	StatusCodes        map[int]int      // HTTP status code counts
	UserAgents         map[string]int   // user agent counts
	ResourceUsage      map[string][]int // resource usage samples (CPU/memory)
	ProcessingDuration time.Duration
	AnalysisPrompt     string // user-supplied analysis prompt
}

// NewLogAnalysisResult 创建新的日志分析结果实例
func NewLogAnalysisResult() *LogAnalysisResult {
	return &LogAnalysisResult{
		TopErrors:         make(map[string]int),
		TopPatterns:       make(map[string]int),
		ErrorDistribution: make(map[string]int),
		TimeBased:         make(map[string]int),
		LogLevels:         make(map[string]int),
		ResponseTimes:     make([]int, 0),
		ResponseTimeStats: make(map[string]int),
		StatusCodes:       make(map[int]int),
		UserAgents:        make(map[string]int),
		ResourceUsage:     make(map[string][]int),
	}
}

// LogPattern 日志分析使用的正则表达式模式
type LogPattern struct {
	ErrorPattern        string
	WarningPattern      string
	InfoPattern         string
	LevelPattern        string
	ResponseTimePattern string
	StatusCodePattern   string
	UserAgentPattern    string
	ResourcePattern     string
	TimestampPattern    string
}

// TimeCategory 响应时间分类
type TimeCategory struct {
	Name      string
	Threshold int
}

// StatusCodeGroup 表示HTTP状态码分组
type StatusCodeGroup struct {
	Name  string
	Start int
	End   int
}
