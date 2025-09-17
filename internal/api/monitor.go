package api

import (
	"github.com/gin-gonic/gin"
	"log"
	"monitor/config"
	"monitor/internal/client"
	"monitor/internal/common"
	"monitor/internal/models"
	"monitor/internal/service/gpu"
	"monitor/internal/types"
	"monitor/util"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ServiceContext struct {
}

func NewServiceContext() *ServiceContext {
	return &ServiceContext{}
}

func (s *ServiceContext) ListClusterName(ctx *gin.Context) {
	result := &common.Result{}
	clusters := gpu.GetClustersNames(ctx)
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"clusterNames": clusters,
	}))
}

func (s *ServiceContext) ListCluster(ctx *gin.Context) {

	result := &common.Result{}
	var params models.ClusterListRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if params.From == "" {
		params.From = "now-5m"
	}
	if params.To == "" {
		params.To = "now"
	}
	if params.Page == 0 {
		params.Page = 1
	}

	if params.Size == 0 {
		params.Size = 10
	}
	baseTime := time.Now()
	from_timestamp, _ := util.ParseTimeInput(params.From, baseTime)
	to_timestamp, _ := util.ParseTimeInput(params.To, baseTime)
	info := gpu.GetClustersInfo(ctx, params, from_timestamp, to_timestamp)
	//------------------------------------------------------------------------------------------------------------------
	//sl := NewSearchRequest(context.Background())
	//res, err := sl.modelQuery.GetQueryOption(0, nil)
	//if err != nil {
	//	log.Println(err)
	//}
	//log.Println("====================================sl.modelQuery.GetQueryOption(0, nil)", res)
	//
	//details, err := sl.modelQuery.GetQueryOption(1, &search.LogLevelReq{
	//	Cluster: "test-910b",
	//})
	//if err != nil {
	//	log.Println(err)
	//}
	//log.Println("====================================sl.modelQuery.GetQueryOption(0, nil)", details)
	//url := config.GetServerConfig().Query
	//
	//payloadone := types.RequestPayload{
	//	Sorts: []string{"timestamp,desc"},
	//	Resource: &types.ResourceFilter{
	//		ClusterFilter:   []string{"52cd3e64-3e9e-4bd9-9b26-53c8c0f03c32"},
	//		NamespaceFilter: []string{"llm"},
	//		ContainerFilter: []string{"qwen25-vl-32b"},
	//		PodFilter:       []string{"mindie-qwen2.5-vl-32b-7b968d84b5-tm798"},
	//	},
	//	StartTime: "2025-09-07T05:47:46.000Z",
	//	EndTime:   "2025-09-08T05:47:46.000Z",
	//	Page:      1,
	//	PageSize:  10,
	//}
	//
	//resp, err := sl.search.MakeContainerSearchQuery(url, payloadone)
	//log.Println(resp)
	//log.Println(err)
	//payloadtwo := types.HistogramRequestPayload{
	//	Resource: &types.ResourceFilter{
	//		ClusterFilter:   []string{"52cd3e64-3e9e-4bd9-9b26-53c8c0f03c32"},
	//		NamespaceFilter: []string{"llm"},
	//		ContainerFilter: []string{"qwen25-vl-32b"},
	//		PodFilter:       []string{"mindie-qwen2.5-vl-32b-7b968d84b5-tm798"},
	//	},
	//	StartTime: "2025-09-07T05:47:46.000Z",
	//	EndTime:   "2025-09-08T05:47:46.000Z",
	//	Interval:  "1440s",
	//}
	//histogramurl := config.GetServerConfig().Histogram
	//respone, err := sl.search.MakeSearchHistogramQuery(histogramurl, payloadtwo)
	//log.Println(respone)
	//if err != nil {
	//	log.Println(err)
	//}
	//log.Println("====================================sl.modelQuery.GetQueryOption(0, nil)", resp)
	//------------------------------------------------------------------------------------------------------------------
	//grafanaConf := config.Grafana
	//iGrafanaService := scene.NewGrafanaService(&grafanaConf)
	//sc := NewScene(iGrafanaService)
	//sc.TesytScnenCountingInfo()
	//------------------------------------------------------------------------------------------------------------------
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": info,
	}))

}

func (s *ServiceContext) ListNodes(ctx *gin.Context) {
	result := &common.Result{}
	var params models.NodesListRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if params.From == "" {
		params.From = "now-5m"
	}
	if params.To == "" {
		params.To = "now"
	}
	if params.Page == 0 {
		params.Page = 1
	}

	if params.Size == 0 {
		params.Size = 10
	}
	baseTime := time.Now()
	from_timestamp, _ := util.ParseTimeInput(params.From, baseTime)
	to_timestamp, _ := util.ParseTimeInput(params.To, baseTime)
	baseUrl := config.GetGrafanaQueryConfig().ClusterBaseURL
	info := gpu.GetNodesInfo(ctx, params, from_timestamp, to_timestamp, baseUrl)
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": info,
	}))
}

func (s *ServiceContext) ClusterDetail(ctx *gin.Context) {
	var result common.Result
	var params models.DetailRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	if params.From == "" {
		params.From = "now-5m"
	}
	if params.To == "" {
		params.To = "now"
	}

	baseTime := time.Now()
	from_timestamp, _ := util.ParseTimeInput(params.From, baseTime)
	to_timestamp, _ := util.ParseTimeInput(params.To, baseTime)

	fromStr := strconv.FormatInt(from_timestamp, 10)
	toStr := strconv.FormatInt(to_timestamp, 10)

	c := config.GetGrafanaQueryConfig()
	client := client.NewDCEClient(ctx, c.ClusterBaseURL, c.InsecureSkipVerify)
	cluNames := client.GetClusterName("/apis/insight.io/v1alpha1/metric/queryrange")
	var clusterName string
	for i := range cluNames {
		if cluNames[i].Cluster == params.Cluster {
			clusterName = cluNames[i].ClusterName
			break
		}
	}

	queries := map[string][]string{
		"from": {fromStr},
		"to":   {toStr},
	}

	modeStr := gpu.GetClusterType(ctx, params.Cluster, from_timestamp, to_timestamp)

	var expuid string

	grafanaQuery := config.GetGrafanaQueryConfig()
	if config.GetGrafanaQueryConfig().Mock == 1 {
		modeStr = "GPU"
	}
	vars := map[string][]string{
		"clustername": {clusterName},
		"node":        {"All"},
	}
	if strings.ToLower(modeStr) == "npu" {
		//uid = types.NpuUid
		//path = types.NpuPath
		expuid = types.Npu_Monitor_Uid_Cluster
		vars["npu"] = []string{"All"}

	} else if strings.ToLower(modeStr) == "gpu" {
		//uid = types.GpuUid
		//path = types.GpuPath
		expuid = types.Gpu_Monitor_Uid_Cluster
		vars["gpu"] = []string{"All"}
	}
	lang := common.LangEn

	clusterInfo := gpu.GetClusterDetailByModel(ctx, params, from_timestamp, to_timestamp, grafanaQuery.ClusterBaseURL, modeStr)
	resPvalue := gpu.GetClusterDetailPValueByModel(ctx, params, from_timestamp, to_timestamp, grafanaQuery.ClusterBaseURL, modeStr, cluNames)
	coreInfo := gpu.GetCoresByCluster(ctx, params, from_timestamp, to_timestamp, grafanaQuery.ClusterBaseURL, cluNames)

	log.Println("GrafanaDashBoard:", grafanaQuery.GrafanaDashBoard)
	//infoUrl := common.BuildGrafanaDashboardURL(uid, path, vars, queries, lang)

	exp := common.BuildGrafanaDashboardURLexp(expuid, vars, queries, lang)
	log.Println("=========================================================new url", exp)
	//modelVar := map[string][]string{
	//	"cluster_name": {clusterName},
	//	"mode":         {strings.ToUpper(modeStr)},
	//}

	//modelUrl := common.BuildGrafanaDashboardURL(types.ModelUid, types.ModelGrafanaPath, modelVar, queries, lang)
	var m models.DetailResponse
	m.Models = clusterInfo
	m.DetailUrl = exp
	m.Pvalues = resPvalue
	m.UsedCore = coreInfo.UsedCore
	m.TotalCore = coreInfo.TotalCore
	m.TypeModel = strings.ToLower(modeStr)
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": m,
	}))
}

func (s *ServiceContext) NodeDetail(ctx *gin.Context) {
	var params models.DetailRequest
	var result common.Result
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if params.From == "" {
		params.From = "now-5m"
	}

	if params.To == "" {
		params.To = "now"
	}

	var clustername string
	clusters := gpu.GetClustersNames(ctx)
	for i := range clusters {
		if clusters[i].Label == params.Cluster {
			clustername = clusters[i].Name
			break
		}
	}

	vars := map[string][]string{
		"node":        {params.Node},
		"clustername": {clustername},
	}

	baseTime := time.Now()
	from_timestamp, _ := util.ParseTimeInput(params.From, baseTime)
	to_timestamp, _ := util.ParseTimeInput(params.To, baseTime)

	modeStr := gpu.GetClusterType(ctx, params.Cluster, from_timestamp, to_timestamp)
	//var uid string
	//var path string
	var baseUrl string
	var expuid string

	baseUrl = config.GetGrafanaQueryConfig().ClusterBaseURL
	if config.GetGrafanaQueryConfig().Mock == 1 {
		modeStr = "GPU"
	}
	if strings.ToLower(modeStr) == "npu" {
		//uid = types.NodeNpuUid
		//path = types.NodeNpuPath
		expuid = types.Npu_Monitor_Uid_Node
		vars["npu"] = []string{"All"}

	} else if strings.ToLower(modeStr) == "gpu" {
		//uid = types.NodeGpuUid
		//path = types.NodeGpuPath
		expuid = types.Gpu_Monitor_Uid_Node
		vars["gpu"] = []string{"All"}
	}

	fromStr := strconv.FormatInt(from_timestamp, 10)
	toStr := strconv.FormatInt(to_timestamp, 10)
	queries := map[string][]string{
		"from": {fromStr},
		"to":   {toStr},
	}

	lang := common.LangEn
	//url := common.BuildGrafanaDashboardURL(uid, path, vars, queries, lang)

	exp := common.BuildGrafanaDashboardURLexp(expuid, vars, queries, lang)
	log.Println("=========================================================new url", exp)

	nodeInfo := gpu.GetNodesDetailByModel(ctx, params, from_timestamp, to_timestamp, baseUrl)
	Pvalues := gpu.GetNodesPvalueDetailByModel(ctx, params, from_timestamp, to_timestamp, baseUrl, modeStr)
	coreInfo := gpu.GetCoresByNode(ctx, params, from_timestamp, to_timestamp, baseUrl)

	//modelUid := types.NodeModelUid
	//modelPath := types.NodeModelGrafanaPath
	//
	//modelVar := map[string][]string{
	//	"node":         {params.Node},
	//	"cluster_name": {clustername},
	//	"mode":         {modeStr},
	//}

	//modelUrl := common.BuildGrafanaDashboardURL(modelUid, modelPath, modelVar, queries, lang)
	var m models.NodeDetailResp
	m.Node = nodeInfo
	m.DetailUrl = exp
	m.Pvalues = Pvalues
	//m.ModellUrl = modelUrl
	m.UsedCore = coreInfo.UsedCore
	m.TotalCore = coreInfo.TotalCore
	m.TypeModel = strings.ToLower(modeStr)
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": m,
	}))
}
