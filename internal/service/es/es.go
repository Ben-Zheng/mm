package es

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/olivere/elastic/v7"
	"log"
	"monitor/config"
	"monitor/internal/client"
	"monitor/internal/types"
	"sort"
	"strings"
	"time"
)

type EsRepo interface {
	Count(from, to int64, statusType string, reqType string, keyword string) (map[string]map[string]int64, error)
	CountByNestedAggs(from, to int64) (map[string]map[string]int64, error)
	GetDocumentFields(from, to int64, statusType string, sceneValue string, modelValue string) ([]map[string]interface{}, error)
	CountByModel(from, to int64) (map[string]map[string]int64, error)
	CountSceneWithModel(from int64, to int64, modelName string) (map[string]int64, error)
	CountDailyLogsByFixedAuthModel(modelValue string, authValue string) ([]types.DateCount, error)
	BatchCountFieldOccurrences(authValues, modelValues []string) (map[string]int64, error)
	CountStatusForAuthorization(authValue string, from, to int64) (map[string]int64, error)

	TotalAccessCountForTokens(tokens []string, from, to int64) (int64, error)                                       //总和调用次数
	CountAllStatusForTokens(tokens []string, from, to int64) (map[string]int64, error)                              //各个状态码的调用次数
	CountStatusForTokens(tokens []string, from, to int64) (successCount, failedCount int64, err error)              //总和的成功调用次数和失败调用次数
	CountModelStatsForAuthorizations(authTokens []string, from, to int64) (map[string]map[string]int64, error)      //各个model的成功调用次数和总的调用次数
	CountTotalSuccessOverTime(authTokens []string, from, to int64, interval string) ([]types.TimeBucketData, error) //折线图
}

type ESService struct {
	ESClient *client.ESClient
	Index    string
}

func NewESService(appConfig config.ESConfig) EsRepo {
	client, err := client.NewEsClient(appConfig)
	if err != nil {
		log.Println("es connect error")
	}
	return &ESService{
		ESClient: client,
		Index:    appConfig.Index,
	}
}

func (e *ESService) CountSceneWithModel(from int64, to int64, modelName string) (map[string]int64, error) {
	const (
		maxAggSize  = 500
		authField   = "http_authorization.keyword"
		modelField  = "http_model.keyword"
		methodField = "method.keyword"
		authAggName = "authorization_count" // 聚合结果名称
	)

	// 时间范围校验
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 构建主查询 (必须条件)
	query := elastic.NewBoolQuery().
		Must(
			elastic.NewTermsQuery(methodField, "POST"),
			elastic.NewTermQuery(modelField, modelName), // 固定模型值条件
			elastic.NewRangeQuery("@timestamp").Gte(from).Lte(to),
		)

	// 调试输出查询DSL
	if src, err := query.Source(); err == nil {
		jsonStr, _ := json.MarshalIndent(src, "", "  ")
		log.Printf("查询DSL:\n%s", jsonStr)
	}

	// 创建聚合查询 (只需单层聚合)
	authAgg := elastic.NewTermsAggregation().
		Field(authField).
		Size(maxAggSize).
		MinDocCount(1) // 排除0文档的桶

	// 执行搜索
	searchResult, err := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不要实际文档
		Aggregation(authAggName, authAgg).
		Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}

	// 处理聚合结果
	resultMap := make(map[string]int64)
	if authTerms, _ := searchResult.Aggregations.Terms(authAggName); authTerms != nil {
		for _, bucket := range authTerms.Buckets {
			// 安全处理各种类型Key
			key := fmt.Sprintf("%v", bucket.Key)
			resultMap[key] = bucket.DocCount

		}
	}
	return resultMap, nil
}

func (e *ESService) Count(from, to int64, statusType string, reqType string, keyword string) (map[string]map[string]int64, error) {
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	boolQuery := elastic.NewBoolQuery()
	boolQuery.Filter(elastic.NewRangeQuery("@timestamp").
		Gte(from).
		Lte(to).
		Format("epoch_millis"))

	switch statusType {
	case "success":
		boolQuery.Must(elastic.NewTermQuery("status", 200))
	case "failed":
		boolQuery.MustNot(elastic.NewTermQuery("status", 200))
	default:
	}

	boolQuery.MustNot(elastic.NewTermQuery("http_model.keyword", "-"))
	boolQuery.MustNot(elastic.NewTermQuery("http_model.keyword", ""))

	authAgg := elastic.NewTermsAggregation().
		Field("http_authorization.keyword").
		Size(1000).
		OrderByKeyDesc().
		MinDocCount(1)

	modelAgg := elastic.NewTermsAggregation().
		Field("http_model.keyword").
		Size(1000).
		OrderByKeyDesc().
		MinDocCount(1).
		Missing("N/A")

	var searchService *elastic.SearchService

	if reqType == "model" {
		boolQuery.Must(elastic.NewTermQuery("http_model.keyword", keyword))
		boolQuery.Must(elastic.NewTermQuery("method.keyword", "POST"))
		modelAgg = modelAgg.SubAggregation("http_info", authAgg)

		searchService = e.ESClient.Client.Search().
			Index(e.Index).
			Query(boolQuery).
			Size(0).
			IgnoreUnavailable(true).
			Aggregation("model_counts", modelAgg)

	} else if reqType == "scene" {
		boolQuery.Must(elastic.NewTermQuery("http_authorization.keyword", keyword))
		boolQuery.Must(elastic.NewTermQuery("method.keyword", "POST"))
		authAgg = authAgg.SubAggregation("http_info", modelAgg)

		searchService = e.ESClient.Client.Search().
			Index(e.Index).
			Query(boolQuery).
			Size(0).
			IgnoreUnavailable(true).
			Aggregation("model_counts", authAgg)
		//model在外层
	} else if reqType == "onModel" {
		boolQuery.Must(elastic.NewTermQuery("method.keyword", "POST"))
		modelAgg = modelAgg.SubAggregation("http_info", authAgg)

		searchService = e.ESClient.Client.Search().
			Index(e.Index).
			Query(boolQuery).
			Size(0).
			IgnoreUnavailable(true).
			Aggregation("model_counts", modelAgg)

		//auth 在外层
	} else if reqType == "onAuth" {
		boolQuery.Must(elastic.NewTermQuery("method.keyword", "POST"))
		authAgg = authAgg.SubAggregation("http_info", modelAgg)

		searchService = e.ESClient.Client.Search().
			Index(e.Index).
			Query(boolQuery).
			Size(0).
			IgnoreUnavailable(true).
			Aggregation("model_counts", authAgg)
	}

	searchResult, err := searchService.Do(context.Background())
	if err != nil {
		return nil, fmt.Errorf("ES query failed: %w", err)
	}

	modelRequestCountMap := make(map[string]map[string]int64)
	authTerms, found := searchResult.Aggregations.Terms("model_counts")
	if !found {
		return modelRequestCountMap, fmt.Errorf("model_counts")
	}

	for _, sceneName := range authTerms.Buckets {
		sceneKey, ok := sceneName.Key.(string)
		if !ok {
			sceneKey = fmt.Sprintf("%v", sceneName.Key) // 处理非字符串键
		}

		modelTerms, ok := sceneName.Aggregations.Terms("http_info")
		if !ok {
			log.Printf("授权分组 %s 中没有找到HTTP模型聚合", sceneKey)
			continue
		}
		modelMap := make(map[string]int64)

		for _, modelBucket := range modelTerms.Buckets {
			modelKey, ok := modelBucket.Key.(string)
			if !ok {
				modelKey = fmt.Sprintf("%v", modelBucket.Key)
			}
			modelMap[modelKey] = modelBucket.DocCount
		}
		modelRequestCountMap[sceneKey] = modelMap
	}

	return modelRequestCountMap, nil
}

// 1、所有场景下的，每个场景的绑定模型服务，本月调用次数，qps/时
// 2、单个场景下的，每个模型的本月调用次数，qps，报错日志
// 3、单个场景下的模型返回时间。
// map[scene][qwen:25,QWQ:20]
func (e *ESService) CountByNestedAggs(from, to int64) (map[string]map[string]int64, error) {
	var (
		query              = elastic.NewBoolQuery()
		termQueries        []elastic.Query
		mustNotTermQueries []elastic.Query
		methodKeyword      = "method.keyword"
		httpModelKeyword   = "http_model.keyword"
		authKeyword        = "http_authorization.keyword"
	)

	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	termQueries = append(termQueries,
		elastic.NewTermsQuery(methodKeyword, "POST"))

	query = query.Must(termQueries...)
	query = query.Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis"))

	mustNotTermQueries = append(mustNotTermQueries,
		elastic.NewTermsQuery(httpModelKeyword, "-"))
	mustNotTermQueries = append(mustNotTermQueries,
		elastic.NewTermsQuery(httpModelKeyword, ""))
	query = query.MustNot(mustNotTermQueries...)

	src, err := query.Source()
	if err != nil {
		log.Printf("构建查询失败: %v", err)
	} else {
		jsonStr, _ := json.MarshalIndent(src, "", "  ")
		fmt.Println("基本查询 DSL:", string(jsonStr))
	}

	authAgg := elastic.NewTermsAggregation().
		Field(authKeyword).
		Size(500).
		OrderByKeyDesc().
		MinDocCount(1)

	modelAgg := elastic.NewTermsAggregation().
		Field(httpModelKeyword).
		Size(500).
		OrderByKeyDesc().
		MinDocCount(1)

	authAgg = authAgg.SubAggregation("http_models", modelAgg)
	Str, _ := authAgg.Source()
	log.Println(Str)
	aggsName := "nested_authorization_models"
	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0).
		IgnoreUnavailable(true).
		SearchType("query_then_fetch").
		Aggregation(aggsName, authAgg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %v", err)
	}
	modelRequestCountMap := make(map[string]map[string]int64)

	authTerms, found := searchResult.Aggregations.Terms(aggsName)
	if !found {
		return modelRequestCountMap, fmt.Errorf("未找到聚合结果")
	}

	for _, sceneName := range authTerms.Buckets {
		sceneKey, ok := sceneName.Key.(string)
		if !ok {
			sceneKey = fmt.Sprintf("%v", sceneName.Key) // 处理非字符串键
		}

		modelTerms, ok := sceneName.Aggregations.Terms("http_models")
		if !ok {
			log.Printf("授权分组 %s 中没有找到HTTP模型聚合", sceneKey)
			continue
		}
		modelMap := make(map[string]int64)
		for _, modelBucket := range modelTerms.Buckets {
			modelKey, ok := modelBucket.Key.(string)
			if !ok {
				modelKey = fmt.Sprintf("%v", modelBucket.Key)
			}
			modelMap[modelKey] = modelBucket.DocCount
		}
		modelRequestCountMap[sceneKey] = modelMap
	}

	return modelRequestCountMap, nil
}

func (e *ESService) GetDocumentFields(from, to int64, statusType string, sceneValue string, modelValue string) ([]map[string]interface{}, error) {
	query := elastic.NewBoolQuery()

	rangeQuery := elastic.NewRangeQuery("@timestamp").
		Format("epoch_millis").
		Gte(from).
		Lte(to)
	query = query.Filter(rangeQuery)

	if modelValue != "" && sceneValue != "" {
		query = query.Must(
			elastic.NewTermQuery("method.keyword", "POST"),
			elastic.NewTermQuery("http_authorization.keyword", sceneValue),
			elastic.NewTermQuery("http_model.keyword", modelValue),
		)
	} else if sceneValue != "" {
		query = query.Must(
			elastic.NewTermQuery("method.keyword", "POST"),
			elastic.NewTermQuery("http_authorization.keyword", sceneValue),
		)
	} else if modelValue != "" {
		query = query.Must(
			elastic.NewTermQuery("method.keyword", "POST"),
			elastic.NewTermQuery("http_model.keyword", modelValue),
		)
	} else {
		query = query.Must(
			elastic.NewTermQuery("method.keyword", "POST"),
		)
	}
	if statusType != "all" {
		switch statusType {
		case "success":
			query = query.Must(elastic.NewTermQuery("status", "200"))
		case "failed":
			query = query.MustNot(elastic.NewTermQuery("status", "200"))
		}
	}

	query = query.MustNot(elastic.NewTermQuery("http_model.keyword", "-"))
	query = query.MustNot(elastic.NewTermQuery("http_model.keyword", ""))

	// 指定要返回的字段
	fields := []string{"_id", "request_time", "upstream_response_time", "request_uri", "path", "time", "status", "http_model", "http_host", "request", "http_authorization"}

	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(100).
		IgnoreUnavailable(true).
		FetchSourceContext(elastic.NewFetchSourceContext(true).Include(fields...)).
		Sort("@timestamp", false)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %v", err)
	}

	results := make([]map[string]interface{}, 0)
	if searchResult.Hits == nil || searchResult.Hits.TotalHits.Value == 0 {
		return results, nil
	}

	for _, hit := range searchResult.Hits.Hits {
		result := make(map[string]interface{})
		if err := json.Unmarshal(hit.Source, &result); err != nil {
			log.Printf("解析文档失败: %v", err)
			continue
		}
		for _, field := range fields {
			if value, exists := result[field]; exists {
				result[field] = value
			} else {
				result[field] = nil
			}
		}
		result["_id"] = hit.Id
		results = append(results, result)

	}
	return results, nil
}

func (e *ESService) CountByModel(from, to int64) (map[string]map[string]int64, error) {
	var (
		query              = elastic.NewBoolQuery()
		termQueries        []elastic.Query
		mustNotTermQueries []elastic.Query
		methodKeyword      = "method.keyword"
		httpModelKeyword   = "http_model.keyword"
		authKeyword        = "http_authorization.keyword"
	)

	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	termQueries = append(termQueries,
		elastic.NewTermsQuery(methodKeyword, "POST"))

	query = query.Must(termQueries...)
	query = query.Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis"))

	mustNotTermQueries = append(mustNotTermQueries,
		elastic.NewTermsQuery(httpModelKeyword, "-"))
	mustNotTermQueries = append(mustNotTermQueries,
		elastic.NewTermsQuery(httpModelKeyword, ""))
	query = query.MustNot(mustNotTermQueries...)

	modelAgg := elastic.NewTermsAggregation().
		Field(httpModelKeyword).
		Size(500).
		OrderByKeyDesc().
		MinDocCount(1).
		Missing("N/A")

	authAgg := elastic.NewTermsAggregation().
		Field(authKeyword).
		Size(500).
		OrderByKeyDesc().
		MinDocCount(1)

	modelAgg = modelAgg.SubAggregation("authorizations", authAgg)

	aggsName := "nested_models_authorizations" // 更新聚合名称以反映新结构
	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0).
		IgnoreUnavailable(true).
		SearchType("query_then_fetch").
		Aggregation(aggsName, modelAgg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %v", err)
	}

	requestCountMap := make(map[string]map[string]int64)

	modelTerms, found := searchResult.Aggregations.Terms(aggsName)
	if !found {
		return requestCountMap, fmt.Errorf("未找到聚合结果")
	}

	for _, modelBucket := range modelTerms.Buckets {
		modelKey, ok := modelBucket.Key.(string)
		if !ok {
			modelKey = fmt.Sprintf("%v", modelBucket.Key)
		}

		authTerms, ok := modelBucket.Aggregations.Terms("authorizations")
		if !ok {
			log.Printf("模型分组 %s 中没有找到授权聚合", modelKey)
			continue
		}

		authMap := make(map[string]int64)
		for _, authBucket := range authTerms.Buckets {
			authKey, ok := authBucket.Key.(string)
			if !ok {
				authKey = fmt.Sprintf("%v", authBucket.Key)
			}
			authMap[authKey] = authBucket.DocCount
		}

		requestCountMap[modelKey] = authMap
	}

	return requestCountMap, nil
}

func (e *ESService) CountDailyLogsByFixedAuthModel(modelValue string, authValue string) ([]types.DateCount, error) {
	const (
		maxAggSize = 500
		dateFormat = "2006-01-02" // Go日期格式模板
	)

	from := time.Now().AddDate(0, 0, -30).UnixMilli()
	to := time.Now().UnixMilli()
	boolQuery := elastic.NewBoolQuery().Must(
		elastic.NewTermQuery("http_authorization.keyword", authValue),
		elastic.NewTermQuery("http_model.keyword", modelValue),
		elastic.NewRangeQuery("@timestamp").
			Gte(from).Lte(to).
			Format("epoch_millis"),
	)

	// 创建日期直方图聚合
	dateHistogramAgg := elastic.NewDateHistogramAggregation().
		Field("@timestamp").
		CalendarInterval("1d").
		MinDocCount(0).
		ExtendedBounds(from, to) // 确保返回完整日期范围// 包含零值日期

	// 执行ES查询
	searchResult, err := e.ESClient.Client.Search().
		Index(e.Index).
		Query(boolQuery).
		Size(0).
		Aggregation("daily_counts", dateHistogramAgg).
		Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}
	log.Printf("Raw Agg Result: %s", searchResult.Aggregations["daily_counts"])
	// 处理结果 - 使用切片保持排序
	var dailyCounts []types.DateCount
	log.Println(searchResult.Aggregations.DateHistogram("daily_counts"))
	if histAgg, found := searchResult.Aggregations.DateHistogram("daily_counts"); found {
		for _, bucket := range histAgg.Buckets {
			date := time.Unix(0, int64(bucket.Key)*int64(time.Millisecond)).Format(dateFormat)
			dailyCounts = append(dailyCounts, types.DateCount{
				Date:  date,
				Count: bucket.DocCount,
			})
		}
	}

	return dailyCounts, nil
}

func (e *ESService) BatchCountFieldOccurrences(authValues, modelValues []string) (map[string]int64, error) {
	if len(authValues) != len(modelValues) {
		return nil, fmt.Errorf("authValues and modelValues must have same length")
	}
	// 获取当前时间（UTC）
	now := time.Now().UTC()

	// 计算一年前的时间
	oneYearAgo := now.AddDate(-1, 0, 0)

	// 转换为毫秒时间戳
	currentMillis := now.UnixNano() / int64(time.Millisecond)
	oneYearAgoMillis := oneYearAgo.UnixNano() / int64(time.Millisecond)

	// 1. 创建基础查询
	baseQuery := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("method.keyword", "POST")).
		MustNot(elastic.NewTermsQuery("http_model.keyword", "-", ""))
	baseQuery.Filter(elastic.NewRangeQuery("@timestamp").
		Gte(oneYearAgoMillis).
		Lte(currentMillis).
		Format("epoch_millis"))

	// 2. 为每个值对创建过滤器
	filtersAgg := elastic.NewFiltersAggregation()
	for i := range authValues {
		pairQuery := elastic.NewBoolQuery().
			Must(elastic.NewTermQuery("http_authorization.keyword", authValues[i])).
			Must(elastic.NewTermQuery("http_model.keyword", modelValues[i]))

		key := fmt.Sprintf("%s|%s", authValues[i], modelValues[i])
		filtersAgg = filtersAgg.FilterWithName(key, pairQuery)
	}

	// 3. 构建搜索请求
	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(baseQuery).
		Aggregation("pairs", filtersAgg).
		Size(0).
		IgnoreUnavailable(true).
		TrackTotalHits(false) // 不需要总命中数

	// 4. 执行查询
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES query failed: %w", err)
	}

	// 5. 解析聚合结果
	return parseAggregationResult(searchResult, authValues, modelValues)
}

func parseAggregationResult(res *elastic.SearchResult, auths, models []string) (map[string]int64, error) {
	agg, found := res.Aggregations.Filters("pairs")
	if !found {
		return nil, errors.New("aggregation 'pairs' not found")
	}

	results := make(map[string]int64)
	for _, bucket := range agg.Buckets {
		key := bucket.Key.(string)
		results[key] = bucket.DocCount
	}

	// 确保所有值对都有结果（包括0计数）
	for i := range auths {
		key := fmt.Sprintf("%s|%s", auths[i], models[i])
		if _, exists := results[key]; !exists {
			results[key] = 0
		}
	}

	return results, nil
}

func (e *ESService) CountStatusForAuthorization(authValue string, from, to int64) (map[string]int64, error) {
	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 创建基础查询
	query := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("method.keyword", "POST")).
		Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis")).
		Must(elastic.NewTermQuery("http_authorization.keyword", authValue)) // 添加授权过滤

	// 调试输出查询DSL
	if src, err := query.Source(); err == nil {
		jsonStr, _ := json.MarshalIndent(src, "", "  ")
		log.Printf("基本查询 DSL: %s", string(jsonStr))
	}

	// 创建状态码聚合
	statusAgg := elastic.NewTermsAggregation().
		Field("status"). // 假设状态字段名为"status"
		Size(100)        // 状态码数量有限，100足够覆盖所有HTTP状态码

	// 执行查询
	searchResult, err := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不需要返回具体文档
		Aggregation("status_counts", statusAgg).
		Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %v", err)
	}

	// 解析聚合结果
	result := make(map[string]int64)
	statusAggResult, found := searchResult.Aggregations.Terms("status_counts")
	if !found {
		return result, nil // 没有数据时返回空map
	}

	for _, statusBucket := range statusAggResult.Buckets {
		statusKey := fmt.Sprintf("%v", statusBucket.Key) // 状态码
		result[statusKey] = statusBucket.DocCount
	}

	return result, nil
}

func (e *ESService) TotalAccessCountForTokens(tokens []string, from, to int64) (int64, error) {
	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return 0, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 如果token切片为空，直接返回0
	if len(tokens) == 0 {
		return 0, nil
	}

	// 将 []string 转换为 []interface{}
	tokenInterfaces := make([]interface{}, len(tokens))
	for i, token := range tokens {
		tokenInterfaces[i] = token
	}

	// 创建基础查询
	query := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("method.keyword", "POST")).
		Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis")).
		Must(elastic.NewTermsQuery("http_authorization.keyword", tokenInterfaces...)) // 使用转换后的切片

	// 调试输出查询DSL
	if src, err := query.Source(); err == nil {
		jsonStr, _ := json.MarshalIndent(src, "", "  ")
		log.Printf("TotalAccessCountForTokens 查询 DSL: %s", string(jsonStr))
	}

	// 使用Count API获取匹配文档总数
	count, err := e.ESClient.Client.Count().
		Index(e.Index).
		Query(query).
		IgnoreUnavailable(true).
		Do(context.Background())

	if err != nil {
		return 0, fmt.Errorf("ES计数查询失败: %v", err)
	}

	return count, nil
}

func (e *ESService) CountStatusForTokens(tokens []string, from, to int64) (successCount, failedCount int64, err error) {
	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return 0, 0, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 如果token切片为空，直接返回0
	if len(tokens) == 0 {
		return 0, 0, nil
	}

	// 将 []string 转换为 []interface{}
	tokenInterfaces := make([]interface{}, len(tokens))
	for i, token := range tokens {
		tokenInterfaces[i] = token
	}

	// 创建基础查询
	query := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("method.keyword", "POST")).
		Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis")).
		Must(elastic.NewTermsQuery("http_authorization.keyword", tokenInterfaces...)).
		MustNot(elastic.NewTermQuery("http_model.keyword", "-")).
		MustNot(elastic.NewTermQuery("http_model.keyword", ""))

	// 创建聚合查询
	successAgg := elastic.NewFilterAggregation().
		Filter(elastic.NewTermQuery("status", "200"))

	failedAgg := elastic.NewFilterAggregation().
		Filter(elastic.NewBoolQuery().MustNot(elastic.NewTermQuery("status", "200")))

	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不需要返回实际文档
		Aggregation("success_count", successAgg).
		Aggregation("failed_count", failedAgg).
		IgnoreUnavailable(true)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("ES查询失败: %v", err)
	}

	// 解析聚合结果
	successAggResult, found := searchResult.Aggregations.Filter("success_count")
	if found {
		successCount = successAggResult.DocCount
	}

	failedAggResult, found := searchResult.Aggregations.Filter("failed_count")
	if found {
		failedCount = failedAggResult.DocCount
	}

	return successCount, failedCount, nil
}

func (e *ESService) CountAllStatusForTokens(tokens []string, from, to int64) (map[string]int64, error) {
	// 验证时间范围
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 如果token切片为空，直接返回空map
	if len(tokens) == 0 {
		return map[string]int64{}, nil
	}

	// 将 []string 转换为 []interface{}
	tokenInterfaces := make([]interface{}, len(tokens))
	for i, token := range tokens {
		tokenInterfaces[i] = token
	}

	// 创建基础查询
	query := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("method.keyword", "POST")).
		Must(elastic.NewRangeQuery("@timestamp").From(from).To(to).Format("epoch_millis")).
		Must(elastic.NewTermsQuery("http_authorization.keyword", tokenInterfaces...)).
		MustNot(elastic.NewTermQuery("http_model.keyword", "-")).
		MustNot(elastic.NewTermQuery("http_model.keyword", ""))

	// 创建状态码聚合
	statusAgg := elastic.NewTermsAggregation().
		Field("status"). // 假设状态字段名为"status"
		Size(100)        // 状态码数量有限，100足够覆盖所有HTTP状态码

	searchService := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不需要返回实际文档
		Aggregation("status_counts", statusAgg).
		IgnoreUnavailable(true)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	searchResult, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %v", err)
	}

	// 解析聚合结果
	result := make(map[string]int64)
	statusAggResult, found := searchResult.Aggregations.Terms("status_counts")
	if !found {
		return result, nil // 没有数据时返回空map
	}

	for _, bucket := range statusAggResult.Buckets {
		statusKey := fmt.Sprintf("%v", bucket.Key) // 状态码
		result[statusKey] = bucket.DocCount
	}

	return result, nil
}

func (e *ESService) CountModelStatsForAuthorizations(authTokens []string, from, to int64) (map[string]map[string]int64, error) {
	const (
		modelField   = "http_model.keyword"
		methodField  = "method.keyword"
		statusField  = "status"
		modelAggName = "model_stats"
	)

	// 时间范围校验
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 如果授权token切片为空，直接返回空结果
	if len(authTokens) == 0 {
		return map[string]map[string]int64{}, nil
	}

	// 将 []string 转换为 []interface{}
	tokenInterfaces := make([]interface{}, len(authTokens))
	for i, token := range authTokens {
		tokenInterfaces[i] = token
	}

	// 构建主查询
	query := elastic.NewBoolQuery().
		Must(
			elastic.NewTermsQuery(methodField, "POST"),
			elastic.NewTermsQuery("http_authorization.keyword", tokenInterfaces...),
			elastic.NewRangeQuery("@timestamp").Gte(from).Lte(to),
		).
		MustNot(
			elastic.NewTermQuery(modelField, "-"),
			elastic.NewTermQuery(modelField, ""),
		)

	// 调试输出查询DSL
	if src, err := query.Source(); err == nil {
		jsonStr, _ := json.MarshalIndent(src, "", "  ")
		log.Printf("CountModelStatsForAuthorizations 查询DSL:\n%s", jsonStr)
	}

	// 创建聚合查询
	// 第一层：按 http_model 分组
	modelAgg := elastic.NewTermsAggregation().
		Field(modelField).
		Size(500) // 假设最多500种模型

	// 第二层：成功调用次数（status=200）
	successAgg := elastic.NewFilterAggregation().
		Filter(elastic.NewTermQuery(statusField, "200"))

	// 将成功聚合添加到模型聚合中
	modelAgg = modelAgg.SubAggregation("success_count", successAgg)

	// 执行搜索
	searchResult, err := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不要实际文档
		Aggregation(modelAggName, modelAgg).
		Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}

	// 处理聚合结果
	resultMap := make(map[string]map[string]int64)
	modelTerms, found := searchResult.Aggregations.Terms(modelAggName)
	if !found || modelTerms == nil {
		return resultMap, nil
	}

	for _, modelBucket := range modelTerms.Buckets {
		modelKey := fmt.Sprintf("%v", modelBucket.Key)

		// 获取总调用次数
		totalCount := modelBucket.DocCount

		// 获取成功调用次数
		successCount := int64(0)
		if successAggResult, found := modelBucket.Aggregations.Filter("success_count"); found {
			successCount = successAggResult.DocCount
		}

		// 添加到结果映射
		resultMap[modelKey] = map[string]int64{
			"total":   totalCount,
			"success": successCount,
		}
	}

	return resultMap, nil
}

func (e *ESService) CountTotalSuccessOverTime(authTokens []string, from, to int64, interval string) ([]types.TimeBucketData, error) {
	const (
		methodField = "method.keyword"
		statusField = "status"
	)

	// 时间范围校验
	if from == 0 || to == 0 || to <= from {
		return nil, fmt.Errorf("invalid time range: from=%d to=%d", from, to)
	}

	// 如果授权token切片为空，直接返回空结果
	if len(authTokens) == 0 {
		return []types.TimeBucketData{}, nil
	}

	// 将 []string 转换为 []interface{}
	tokenInterfaces := make([]interface{}, len(authTokens))
	for i, token := range authTokens {
		tokenInterfaces[i] = token
	}

	// 构建主查询
	query := elastic.NewBoolQuery().
		Must(
			elastic.NewTermsQuery(methodField, "POST"),
			elastic.NewTermsQuery("http_authorization.keyword", tokenInterfaces...),
			elastic.NewTermQuery(statusField, "200"), // 只统计成功调用
			elastic.NewRangeQuery("@timestamp").Gte(from).Lte(to),
		).
		MustNot(
			elastic.NewTermQuery("http_model.keyword", "-"),
			elastic.NewTermQuery("http_model.keyword", ""),
		)

	// 创建日期直方图聚合
	dateHistogramAgg := elastic.NewDateHistogramAggregation().
		Field("@timestamp").
		FixedInterval(interval)
	//Format("HH:mm") // 格式化为小时:分钟

	// 根据间隔动态设置格式
	switch {
	case strings.Contains(interval, "y") || strings.Contains(interval, "year"):
		dateHistogramAgg = dateHistogramAgg.Format("yyyy")
	case strings.Contains(interval, "M") || strings.Contains(interval, "month"):
		dateHistogramAgg = dateHistogramAgg.Format("yyyy-MM")
	case strings.Contains(interval, "w") || strings.Contains(interval, "week"):
		dateHistogramAgg = dateHistogramAgg.Format("yyyy-'W'ww")
	case strings.Contains(interval, "d") || strings.Contains(interval, "day"):
		dateHistogramAgg = dateHistogramAgg.Format("yyyy-MM-dd")
	default: // 小时、分钟、秒
		dateHistogramAgg = dateHistogramAgg.Format("HH:mm")
	}
	// 执行搜索
	searchResult, err := e.ESClient.Client.Search().
		Index(e.Index).
		Query(query).
		Size(0). // 不要实际文档
		Aggregation("time_buckets", dateHistogramAgg).
		Do(context.Background())

	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}

	// 处理聚合结果
	var results []types.TimeBucketData
	histogramAgg, found := searchResult.Aggregations.DateHistogram("time_buckets")
	if !found || histogramAgg == nil {
		return results, nil
	}

	for _, bucket := range histogramAgg.Buckets {
		if bucket.KeyAsString == nil {
			log.Printf("KeyAsString is nil for bucket with key: %v", bucket.Key)
			continue
		}

		keyStr := *bucket.KeyAsString

		// 检查时间格式 - 可能是简化的 HH:mm 格式
		if len(keyStr) == 5 && keyStr[2] == ':' {
			// 直接使用 HH:mm 格式，无需解析
			results = append(results, types.TimeBucketData{
				Time:  keyStr, // 直接使用原始值 "08:29"
				Count: bucket.DocCount,
			})
		} else {
			results = append(results, types.TimeBucketData{
				Time:  keyStr, // 格式化为 "HH:mm"
				Count: bucket.DocCount,
			})
		}
	}
	// 按时间排序（确保数据点按时间顺序排列）
	sort.Slice(results, func(i, j int) bool {
		return results[i].Time < results[j].Time
	})
	return results, nil
}
