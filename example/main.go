package main

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"

	"github.com/funtea/jsonv2-stream-parser/jsonv2parser"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 模拟你的 storage 包结构体
type SCAResult struct {
	Modules []Module `json:"modules"`
}

type Module struct {
	Key           string `json:"key"`
	BinaryAnalyze []byte `json:"binary_analyze"`
}

// 模拟你的 storage.SCABinaryAnalyze 服务
type SCABinaryAnalyze struct{}

func (s *SCABinaryAnalyze) SaveBinaryAnalyzeToFile(ctx context.Context, data []byte, saveKey, projectId, subtaskId string) string {
	// 模拟：保存二进制数据到文件，返回路径
	return fmt.Sprintf("/tmp/sca/%s/%s/%s.bin", projectId, subtaskId, saveKey)
}

// 模拟你的 util.GetMd5pro
func GetMd5pro(key string) string {
	// 简化示例：直接返回key（实际替换为MD5逻辑）
	return key
}

// 适配你的 FinishUnMarshalJsonV2 逻辑
func finishUnMarshalJsonV2(c *gin.Context) {
	var (
		input          SCAResult
		binaryFilePath = make(map[string]string)
		projectId      = c.Param("projectId")
		subtaskId      = c.Param("subtaskId")
		isFix          = c.Query("isFix") == "true"
		ctx            = context.Background()
	)

	// 自定义解析逻辑（对应你的业务）
	customUnmarshaler := func(dec *jsontext.Decoder, dst any) error {
		module := dst.(*Module)
		type Dto Module
		var dstDto Dto

		// 解析JSON节点
		if err := jsonv2parser.UnmarshalNode(dec, &dstDto); err != nil {
			return err
		}
		*module = Module(dstDto)

		// 业务逻辑：保存二进制数据到文件
		if !isFix && len(dstDto.BinaryAnalyze) > 0 {
			service := &SCABinaryAnalyze{}
			saveKey := GetMd5pro(module.Key)
			savePath := service.SaveBinaryAnalyzeToFile(ctx, dstDto.BinaryAnalyze, saveKey, projectId, subtaskId)
			if savePath != "" {
				binaryFilePath[saveKey] = savePath
			}
		}

		// 清空二进制字段，减少内存占用
		module.BinaryAnalyze = nil
		return nil
	}

	// 创建解析器并执行解析
	parser := jsonv2parser.NewStreamParser(customUnmarshaler)
	if err := parser.Parse(c.Request.Body, &input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("解析失败: %v", err)})
		return
	}

	// 返回结果
	c.JSON(http.StatusOK, gin.H{
		"modules":          input.Modules,
		"binary_file_path": binaryFilePath,
		"msg":              "解析完成",
	})
}

type TestStruct struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func main() {
	// 运行流式解析演示
	fmt.Println("\n启动Web服务器...")

	r := gin.Default()
	logger, _ := zap.NewProduction()
	zap.ReplaceGlobals(logger)

	// 注册接口（对应你的业务路由）
	r.POST("/sca/:projectId/:subtaskId/finish", finishUnMarshalJsonV2)

	// 启动服务
	if err := r.Run(":8080"); err != nil {
		logger.Fatal("服务启动失败", zap.Error(err))
	}
}
