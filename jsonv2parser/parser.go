package jsonv2parser

import (
	"encoding/json/jsontext" // 引入jsontext包（json/v2的底层解码器）
	jsonV2 "encoding/json/v2"
	"io"
)

// UnmarshalerFunc 定义自定义反序列化函数类型
type UnmarshalerFunc func(*jsontext.Decoder, any) error

// StreamParser 流式JSON解析器
type StreamParser struct {
	unmarshalers []UnmarshalerFunc
}

// NewStreamParser 创建新的流式解析器实例
func NewStreamParser(unmarshalers ...UnmarshalerFunc) *StreamParser {
	return &StreamParser{
		unmarshalers: unmarshalers,
	}
}

// Parse 解析输入流到目标对象
func (sp *StreamParser) Parse(reader io.Reader, target any) error {
	// 如果有自定义unmarshalers，则使用它们
	opts := make([]jsonV2.Options, 0, len(sp.unmarshalers))
	for _, unmarshaler := range sp.unmarshalers {
		opt := jsonV2.WithUnmarshalers(jsonV2.UnmarshalFromFunc(unmarshaler))
		opts = append(opts, opt)
	}

	return jsonV2.UnmarshalRead(reader, target, opts...)
}

// UnmarshalNode 解析单个JSON节点
func UnmarshalNode(dec *jsontext.Decoder, target any) error {
	return jsonV2.UnmarshalDecode(dec, target)
}
