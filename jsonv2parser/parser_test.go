package jsonv2parser

import (
	"encoding/json/jsontext"
	jsonV2 "encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStruct 测试用的数据结构
type TestStruct struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// CustomTestStruct 带有自定义处理的数据结构
type CustomTestStruct struct {
	Name      string `json:"name"`
	Value     int    `json:"value"`
	Processed string `json:"processed"` // 经过自定义处理的字段
}

func TestStreamParser_Parse(t *testing.T) {
	t.Run("With Custom Unmarshaler", func(t *testing.T) {
		jsonData := `{"name":"test","value":123}`
		reader := strings.NewReader(jsonData)

		customUnmarshaler := func(dec *jsontext.Decoder, dst any) error {
			// 这里可以添加自定义逻辑
			type Dto CustomTestStruct
			var dto Dto

			// 先用默认方式解析
			if err := UnmarshalNode(dec, &dto); err != nil {
				return err
			}

			// 自定义处理
			dto.Processed = "processed_" + dto.Name

			// 转换回目标类型
			target := dst.(*CustomTestStruct)
			*target = CustomTestStruct(dto)

			return nil
		}

		var result CustomTestStruct
		parser := NewStreamParser(customUnmarshaler)
		err := parser.Parse(reader, &result)

		assert.NoError(t, err)
		assert.Equal(t, "test", result.Name)
		assert.Equal(t, 123, result.Value)
		assert.Equal(t, "processed_test", result.Processed)
	})
}

func TestUnmarshalNode(t *testing.T) {
	jsonData := `{"name":"node","value":789}`
	decoder := jsontext.NewDecoder(strings.NewReader(jsonData))

	var result TestStruct
	err := UnmarshalNode(decoder, &result)

	assert.NoError(t, err)
	assert.Equal(t, "node", result.Name)
	assert.Equal(t, 789, result.Value)
}

func TestStreamParser_ParseArray(t *testing.T) {
	t.Run("JSON Array Parsing", func(t *testing.T) {
		jsonData := `[{"name":"first","value":1},{"name":"second","value":2}]`
		reader := strings.NewReader(jsonData)

		var results []TestStruct
		parser := NewStreamParser()
		err := parser.Parse(reader, &results)

		assert.NoError(t, err)
		assert.Len(t, results, 2)
		assert.Equal(t, "first", results[0].Name)
		assert.Equal(t, 1, results[0].Value)
		assert.Equal(t, "second", results[1].Name)
		assert.Equal(t, 2, results[1].Value)
	})
}

func BenchmarkStreamParser_Parse(b *testing.B) {
	jsonData := `{"name":"benchmark","value":999}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := strings.NewReader(jsonData)
		var result TestStruct
		parser := NewStreamParser()
		_ = parser.Parse(reader, &result)
	}
}

func BenchmarkStandardJSONParse(b *testing.B) {
	jsonData := `{"name":"benchmark","value":999}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := strings.NewReader(jsonData)
		var result TestStruct
		_ = jsonV2.UnmarshalRead(reader, &result)
	}
}
