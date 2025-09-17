package api

import (
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"monitor/config"
	"monitor/internal/client"
	"monitor/internal/service/search"
	"monitor/internal/types"
	"net/http"
	"strings"
	"time"
)

type SearchRequest struct {
	modelQuery *search.ModelQuery
	search     *search.Search
}

func NewSearchRequest(ctx context.Context) *SearchRequest {
	searchDomain := search.NewSearch(ctx)
	modelDomain := search.NewModelsQuery(ctx)
	return &SearchRequest{
		search:     searchDomain,
		modelQuery: modelDomain,
	}
}

// 定义响应结构体
type Item struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

type Pagination struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Pages    int `json:"pages"`
}

type Response struct {
	Items      []Item     `json:"items"`
	Pagination Pagination `json:"pagination"`
}

func (s *SearchRequest) GetClusters(ctx *gin.Context) {
	details, err := s.modelQuery.GetQueryOption(0, nil)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	items := make([]Item, 0)
	for i := range details {
		info := strings.Split(i, ":")
		items = append(items, Item{Name: info[0], Label: info[1]})
	}

	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, Item{Name: "mockDataCluster"})
	}

	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}

	ctx.JSON(http.StatusOK, response)
}

func (s *SearchRequest) GetNamespaces(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	details, err := s.modelQuery.GetQueryOption(1, &search.LogLevelReq{
		Cluster: cluster,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	//result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, Item{Name: "mockDataNamespace"})
	}

	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, response)
}

func (s *SearchRequest) GetPods(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	namespace := ctx.Param("namespace")

	details, err := s.modelQuery.GetQueryOption(2, &search.LogLevelReq{
		Cluster:   cluster,
		Namespace: namespace,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	//result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}

	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, Item{Name: "mockDataPod"})
	}

	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, response)
}

func (s *SearchRequest) GetContainers(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	namespace := ctx.Param("namespace")
	pod := ctx.Param("pod")

	details, err := s.modelQuery.GetQueryOption(3, &search.LogLevelReq{
		Cluster:   cluster,
		Namespace: namespace,
		Pod:       pod,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	//result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, Item{Name: "mockDataContainer"})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, response)
}

func (s *SearchRequest) GetNodes(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	details, err := s.modelQuery.GetQueryOption(4, &search.LogLevelReq{
		Cluster: cluster,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	//result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, Item{Name: "mockDataNodes"})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, response)
}

type PathResp struct {
	Paths []string `json:"paths"`
}

func (s *SearchRequest) GetFilePath(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	node := ctx.Param("node")
	s.modelQuery.Client = s.search.Client
	details, err := s.modelQuery.GetQueryOption(5, &search.LogLevelReq{
		Cluster: cluster,
		Node:    node,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	items := make([]string, 0)
	for i := range details {
		items = append(items, i)
	}
	mock := config.GetServerConfig().Mock
	if mock == "search" {
		items = append(items, "mockDataFilePath")
	}
	ctx.JSON(http.StatusOK, PathResp{
		Paths: items,
	})
}

func (s *SearchRequest) PostQuery(ctx *gin.Context) {
	var payload types.RequestPayload

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	var resp *client.LogQueryResponse
	url := config.GetServerConfig().Query
	//var result common.Result
	resp, err := s.search.MakeSearchQuery(url, payload)
	if config.GetServerConfig().Mock == "search" {
		mockData := client.LogQueryResponse{
			Items: []client.LogEntry{
				{
					Log:       "User login successful: john.doe@example.com",
					Timestamp: time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "auth-service",
						"env":     "production",
						"level":   "info",
						"user_id": "12345",
					},
				},
				{
					Log:       "API request received: GET /api/users",
					Timestamp: time.Now().Add(-25 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":        "api-gateway",
						"env":        "staging",
						"level":      "debug",
						"request_id": "req-67890",
					},
				},
				{
					Log:       "Database connection pool exhausted",
					Timestamp: time.Now().Add(-20 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "db-service",
						"env":     "production",
						"level":   "error",
						"service": "mysql",
					},
				},
				{
					Log:       "Order processed: order_id=ORD-20230909-001",
					Timestamp: time.Now().Add(-15 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":       "order-service",
						"env":       "production",
						"level":     "info",
						"order_id":  "ORD-20230909-001",
						"user_id":   "67890",
						"total_amt": "149.99",
					},
				},
				{
					Log:       "Cache miss for key: user_profile_12345",
					Timestamp: time.Now().Add(-10 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "cache-service",
						"env":     "production",
						"level":   "warning",
						"key":     "user_profile_12345",
						"service": "redis",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
			},
			Pagination: client.PaginationInfo{
				Total:    11, // 总日志条目数
				Page:     1,  // 当前页码
				PageSize: 10, // 每页显示数量
				Pages:    21, // 总页数 (125/6 ≈ 20.83 → 21页)
			},
		}
		resp = &mockData
	}

	if err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *SearchRequest) PostHistogram(ctx *gin.Context) {
	var payload types.HistogramRequestPayload

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	var resp *client.Response
	url := config.GetServerConfig().Histogram
	//var result common.Result
	resp, err := s.search.MakeSearchHistogramQuery(url, payload)

	if config.GetServerConfig().Mock == "search" {
		mockData := client.Response{
			Items: []client.PodResponseItem{
				{
					Timestamp: time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
					Count:     "125",
				},
				{
					Timestamp: time.Now().Add(-25 * time.Minute).Format(time.RFC3339),
					Count:     "142",
				},
				{
					Timestamp: time.Now().Add(-20 * time.Minute).Format(time.RFC3339),
					Count:     "167",
				},
				{
					Timestamp: time.Now().Add(-15 * time.Minute).Format(time.RFC3339),
					Count:     "203",
				},
				{
					Timestamp: time.Now().Add(-10 * time.Minute).Format(time.RFC3339),
					Count:     "189",
				},
				{
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Count:     "156",
				},
				{
					Timestamp: time.Now().Format(time.RFC3339),
					Count:     "132",
				},
			},
		}
		resp = &mockData
	}
	if err != nil {
		ctx.JSON(500, gin.H{"error": "internal service error"})
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (s *SearchRequest) LogExporter(ctx *gin.Context) {
	var payload client.ExporterRequest

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Export
	//var result common.Result
	var resp *client.ExporterResp
	resp, err := s.search.MakeExportReq(url, payload)

	if config.GetServerConfig().Mock == "search" {
		resp = &client.ExporterResp{Url: "testMockData"}
	}

	if err != nil {
		log.Println(err)
		ctx.JSON(500, gin.H{"error": "internal service error"})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *SearchRequest) LogContext(ctx *gin.Context) {
	var payload types.PodContextRequestBody
	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Context

	var resp *client.LogQueryResponse
	resp, err := s.search.MakeContextQuery(url, payload)

	if config.GetServerConfig().Mock == "search" {
		mockData := client.LogQueryResponse{
			Items: []client.LogEntry{
				{
					Log:       "User login successful: john.doe@example.com",
					Timestamp: time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "auth-service",
						"env":     "production",
						"level":   "info",
						"user_id": "12345",
					},
				},
				{
					Log:       "API request received: GET /api/users",
					Timestamp: time.Now().Add(-25 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":        "api-gateway",
						"env":        "staging",
						"level":      "debug",
						"request_id": "req-67890",
					},
				},
				{
					Log:       "Database connection pool exhausted",
					Timestamp: time.Now().Add(-20 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "db-service",
						"env":     "production",
						"level":   "error",
						"service": "mysql",
					},
				},
				{
					Log:       "Order processed: order_id=ORD-20230909-001",
					Timestamp: time.Now().Add(-15 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":       "order-service",
						"env":       "production",
						"level":     "info",
						"order_id":  "ORD-20230909-001",
						"user_id":   "67890",
						"total_amt": "149.99",
					},
				},
				{
					Log:       "Cache miss for key: user_profile_12345",
					Timestamp: time.Now().Add(-10 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":     "cache-service",
						"env":     "production",
						"level":   "warning",
						"key":     "user_profile_12345",
						"service": "redis",
					},
				},
				{
					Log:       "Payment processed successfully: tx_id=TX-987654",
					Timestamp: time.Now().Add(-5 * time.Minute).Format(time.RFC3339),
					Labels: map[string]string{
						"app":    "payment-service",
						"env":    "production",
						"level":  "info",
						"tx_id":  "TX-987654",
						"amount": "89.99",
						"method": "credit_card",
					},
				},
			},
			Pagination: client.PaginationInfo{
				Total:    125, // 总日志条目数
				Page:     1,   // 当前页码
				PageSize: 6,   // 每页显示数量
				Pages:    21,  // 总页数 (125/6 ≈ 20.83 → 21页)
			},
		}
		resp = &mockData
	}
	if err != nil {
		log.Println(err)
		ctx.JSON(500, gin.H{"error": "Internal service error"})
		return
	}
	ctx.JSON(http.StatusOK, resp)
}
