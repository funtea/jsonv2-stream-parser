# jsonv2-stream-parser

基于Go 1.25的json/v2包构建的流式JSON解析器，支持高效的内存友好的JSON解析，特别适用于处理大型JSON文档、流式数据处理和自定义反序列化逻辑。

## 特性

- **流式解析**: 支持逐个处理JSON数组中的元素，无需将整个文档加载到内存
- **自定义反序列化**: 支持自定义反序列化逻辑，方便处理复杂业务场景
- **内存友好**: 适合处理大型JSON文档，避免内存溢出
- **兼容json/v2**: 基于Go最新的json/v2包，提供更好的性能和功能

## 安装

```bash
go get github.com/funtea/jsonv2-stream-parser
```

## 快速开始

### 基本用法

```go
package main

import (
    "strings"
    
    "github.com/funtea/jsonv2-stream-parser/jsonv2parser"
)

type MyStruct struct {
    Name  string `json:"name"`
    Value int    `json:"value"`
}

func main() {
    jsonData := `{"name":"test","value":123}`
    reader := strings.NewReader(jsonData)
    
    var result MyStruct
    parser := jsonv2parser.NewStreamParser()
    err := parser.Parse(reader, &result)
    if err != nil {
        panic(err)
    }
    
    // result.Name = "test", result.Value = 123
}
```

### 流式处理大型数组

```go
// 处理大型JSON数组，逐个处理元素而不将整个数组加载到内存
largeJSON := `
[
  {"name": "item1", "value": 1},
  {"name": "item2", "value": 2},
  {"name": "item3", "value": 3}
]
`

reader := strings.NewReader(largeJSON)

handler := func(item any) error {
    myItem := item.(MyStruct)
    // 在这里处理每个项目
    fmt.Printf("处理项目: %+v\n", myItem)
    return nil
}

var template MyStruct
err := jsonv2parser.ParseStreaming(reader, handler, template)
if err != nil {
    panic(err)
}
```

### 自定义反序列化逻辑

```go
customUnmarshaler := func(dec *jsontext.Decoder, dst any) error {
    // 自定义解析逻辑
    type Dto MyStruct
    var dto Dto
    
    if err := jsonv2parser.UnmarshalNode(dec, &dto); err != nil {
        return err
    }
    
    // 可以在这里添加额外的处理逻辑
    dto.Name = "processed_" + dto.Name
    
    target := dst.(*MyStruct)
    *target = MyStruct(dto)
    
    return nil
}

var result MyStruct
parser := jsonv2parser.NewStreamParser(customUnmarshaler)
err := parser.Parse(reader, &result)
```

## API参考

### `NewStreamParser(...UnmarshalerFunc) *StreamParser`

创建一个新的流式解析器实例，可选择传入自定义反序列化器。

### `StreamParser.Parse(io.Reader, any) error`

解析输入流到目标对象。

### `ParseStreaming(io.Reader, func(any) error, any) error`

流式解析JSON数组，对每个元素调用处理函数。

### `ParseStreamingWithCustomUnmarshaler(io.Reader, func(any) error, any, UnmarshalerFunc) error`

带自定义反序列化器的流式解析。

### `UnmarshalNode(*jsontext.Decoder, any) error`

解析单个JSON节点。

## 使用场景

- 处理大规模JSON日志文件（如JSONL格式）
- 实现高性能API网关中的请求体解析
- 构建ETL工具中的数据流解析模块
- 支持SSE（Server-Sent Events）或WebSocket中的结构化消息解析
- 避免OOM的内存安全反序列化方案

## 许可证

MIT