package excel

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

// Mock数据生成函数
func generateMockData() []ServiceRecord {
	rand.Seed(time.Now().UnixNano())

	// 模拟数据
	environments := []string{"生产环境", "测试环境", "开发环境"}
	scenes := []string{"智能客服", "语音助手", "图像识别", "数据分析", "推荐系统", "文本生成", "机器翻译", "内容审核"}
	appModes := []string{"内部应用", "外部应用", "混合模式"}
	departments := []string{"AI研发部", "大数据部", "产品技术部", "创新实验室"}
	callMethods := []string{"API调用", "SDK集成", "直接调用"}
	responsiblePersons := []string{"张三", "李四", "王五", "赵六", "钱七", "孙八"}
	models := []string{"GPT-4", "文心一言", "通义千问", "ChatGLM", "Claude", "LLaMA"}
	teams := []string{"AI平台组", "算法组", "后端组", "前端组"}

	var mockData []ServiceRecord

	// 生成30条模拟记录
	for i := 1; i <= 30; i++ {
		record := ServiceRecord{
			Environment:       environments[rand.Intn(len(environments))],
			SerialNumber:      i,
			Scene:             scenes[rand.Intn(len(scenes))],
			AppMode:           appModes[rand.Intn(len(appModes))],
			Department:        departments[rand.Intn(len(departments))],
			CallMethod:        callMethods[rand.Intn(len(callMethods))],
			ResponsiblePerson: responsiblePersons[rand.Intn(len(responsiblePersons))],
			Model:             models[rand.Intn(len(models))],
			Concurrency:       rand.Intn(100) + 1,
			CallVolume:        rand.Intn(10000) + 100,
			CallHistory:       rand.Intn(100000) + 1000,
			Team:              teams[rand.Intn(len(teams))],
		}
		mockData = append(mockData, record)
	}

	// 打印模拟数据
	for _, record := range mockData {
		fmt.Printf("环境: %s, 序号: %d, 场景: %s, 应用模式: %s, 部门: %s, 调用方式: %s, 负责人: %s, 模型: %s, 并发: %d, 本期调用: %d, 累计调用: %d, 团队: %s\n",
			record.Environment,
			record.SerialNumber,
			record.Scene,
			record.AppMode,
			record.Department,
			record.CallMethod,
			record.ResponsiblePerson,
			record.Model,
			record.Concurrency,
			record.CallVolume,
			record.CallHistory,
			record.Team)
	}

	return mockData
}

func TestGenerateServiceLedger(t *testing.T) {
	// 创建时间段（上周五到本周五）
	from, to := getFridayTimestamps()

	// 创建ServiceLedgerDetail实例
	excelGenerator := NewLargeInvokingexcel(from, to)

	// 生成模拟数据
	mockRecords := generateMockData()
	//estimateMap := generateEstimateMap()

	// 调用方法生成Excel
	fileName := excelGenerator.GenerateLedgerExcel(mockRecords)

	if fileName == "" {
		t.Fatal("Excel文件生成失败")
	}

	fmt.Printf("成功生成Excel文件: %s\n", fileName)
	fmt.Println("请检查文件内容是否符合预期:")
	fmt.Println("1. 环境分组是否正确（生产环境、测试环境、开发环境）")
	fmt.Println("2. 模型分组合并是否正确（GPT-4, Claude等）")
	fmt.Println("3. 合计行计算是否正确（每个模型后有合计行）")
	fmt.Println("4. 数字格式化是否正确（带千位分隔符）")
	fmt.Println("5. 预估支撑并发数映射是否正确")
}

// 获取上周五到本周五的时间戳
func getFridayTimestamps() (int64, int64) {
	now := time.Now()
	loc := now.Location()

	// 获取本周五中午12点
	currentWeekday := int(now.Weekday())
	daysUntilFriday := (5 - currentWeekday + 7) % 7
	thisFriday := now.AddDate(0, 0, daysUntilFriday)
	thisFridayNoon := time.Date(
		thisFriday.Year(),
		thisFriday.Month(),
		thisFriday.Day(),
		12, 0, 0, 0,
		loc,
	)

	// 获取上周五中午12点
	lastFridayNoon := thisFridayNoon.AddDate(0, 0, -7)

	// 转换为13位时间戳（毫秒）
	from := lastFridayNoon.UnixNano() / int64(time.Millisecond)
	to := thisFridayNoon.UnixNano() / int64(time.Millisecond)

	return from, to
}
