package api

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"monitor/config"
	"monitor/internal/common"
	"monitor/internal/models"
	"monitor/internal/service/scene"
	"monitor/internal/types"
	"net/http"
	"strconv"
	"time"
)

type Scene struct {
	iGrafanaService scene.IGrafanaService
}

func NewScene(iGrafanaService scene.IGrafanaService) *Scene {
	if config.GetServerConfig().Mock == "search" {
		return &Scene{}
	}
	return &Scene{
		iGrafanaService: iGrafanaService,
	}
}

func (s *Scene) GetScenes(ctx *gin.Context) {
	result := &common.Result{}
	sceneLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}
	sl := scene.NewSceneReq(sceneLabel)
	nameList, err := sl.SceneList(models.SceneListRequest{})
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{"data": nameList}))
}

func (s *Scene) CountScenes(ctx *gin.Context) {

	result := &common.Result{}
	var params models.SceneListRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if params.From == "" || params.To == "" {
		now := time.Now()
		currentTimestamp := now.UnixMilli()
		fifteenDaysAgo := now.AddDate(0, 0, -30)
		fifteenDaysAgoTimestamp := fifteenDaysAgo.UnixMilli()
		params.To = strconv.FormatInt(currentTimestamp, 10)
		params.From = strconv.FormatInt(fifteenDaysAgoTimestamp, 10)
	}

	if params.Size == 0 {
		params.Size = 20
	}
	if params.Page == 0 {
		params.Page = 1
	}
	scnenLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusOK, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}
	sl := scene.NewSceneReq(scnenLabel)
	cards, err := sl.SceneCountCards(params)

	ctx.JSON(http.StatusOK, result.Success(gin.H{"data": cards}))

}

func (s *Scene) CountModels(ctx *gin.Context) {

	result := &common.Result{}
	var params models.SceneWithCodeRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	if params.AuthCode == "" {
		ctx.JSON(http.StatusInternalServerError,
			result.Fail(http.StatusInternalServerError, "Internal service error"))
	}

	if params.From == "" || params.To == "" {
		now := time.Now()
		currentTimestamp := now.UnixMilli()
		fifteenDaysAgo := now.AddDate(0, 0, -30)
		fifteenDaysAgoTimestamp := fifteenDaysAgo.UnixMilli()
		params.To = strconv.FormatInt(currentTimestamp, 10)
		params.From = strconv.FormatInt(fifteenDaysAgoTimestamp, 10)
	}
	scnenLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	sl := scene.NewSceneReq(scnenLabel)
	models, err := sl.SceneCountWithModel(params)
	detail, err := sl.SceneCountWithLog(params)
	detail.Models = models

	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusOK, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": detail,
	}))
}
func logSceneCountResponse(resp *types.SceneCountWithCodeResp) {
	// 将结构体转换为 JSON
	jsonData, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		log.Printf("无法将响应转换为 JSON: %v", err)
		return
	}

	// 打印 JSON 格式的响应
	log.Printf("响应内容:\n%s", string(jsonData))
}
func (s *Scene) TesytScnenCountingInfo() {
	var params models.SceneCountWithCodeRequest
	if params.From == "" || params.To == "" {
		now := time.Now()
		currentTimestamp := now.UnixMilli()
		fifteenDaysAgo := now.AddDate(0, 0, -30)
		fifteenDaysAgoTimestamp := fifteenDaysAgo.UnixMilli()
		params.To = strconv.FormatInt(currentTimestamp, 10)
		params.From = strconv.FormatInt(fifteenDaysAgoTimestamp, 10)
	}

	sceneLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	if err != nil {
		log.Println("grafana error", err)
	}

	sl := scene.NewSceneReq(sceneLabel)
	data, err := sl.SceneCount(params)
	log.Println("-------------------------------------------------")
	logSceneCountResponse(data)
}

// 场景计量监控
func (s *Scene) SceneCountingInfo(ctx *gin.Context) {
	result := &common.Result{}
	var params models.SceneCountWithCodeRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if params.From == "" || params.To == "" {
		now := time.Now()
		currentTimestamp := now.UnixMilli()
		fifteenDaysAgo := now.AddDate(0, 0, -30)
		fifteenDaysAgoTimestamp := fifteenDaysAgo.UnixMilli()
		params.To = strconv.FormatInt(currentTimestamp, 10)
		params.From = strconv.FormatInt(fifteenDaysAgoTimestamp, 10)
	}

	sceneLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}

	if config.GetServerConfig().Mock == "search" {
		params.SceneName = "信用卡审批支持助手"
	}
	sl := scene.NewSceneReq(sceneLabel)
	data, err := sl.SceneCount(params)
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": data,
	}))
}

func (s *Scene) CountModelDetail(ctx *gin.Context) {
	result := &common.Result{}
	var params models.SceneWithCodeRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	if params.From == "" || params.To == "" {
		now := time.Now()
		currentTimestamp := now.UnixMilli()
		fifteenDaysAgo := now.AddDate(0, 0, -30)
		fifteenDaysAgoTimestamp := fifteenDaysAgo.UnixMilli()
		params.To = strconv.FormatInt(currentTimestamp, 10)
		params.From = strconv.FormatInt(fifteenDaysAgoTimestamp, 10)
	}

	scnenLabel, err := s.iGrafanaService.GenerateApiSixScenarioKeyMap()
	sl := scene.NewSceneReq(scnenLabel)

	reqTimeResp, err := sl.ModelRequestTime(params)
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusOK, result.Fail(http.StatusInternalServerError, "Internal service error"))
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": reqTimeResp,
	}))
}
