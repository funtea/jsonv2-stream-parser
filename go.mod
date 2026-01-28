module github.com/funtea/jsonv2-stream-parser

go 1.25

require (
	github.com/gin-gonic/gin v1.9.1 // 可选，适配Gin场景
	go.uber.org/zap v1.26.0         // 可选，日志
	github.com/stretchr/testify v1.8.4 // 添加测试依赖
)

require (
	github.com/bytedance/sonic v1.9.1 // 可选，高性能JSON
	github.com/gabriel-vasile/mimetype v1.4.3
	github.com/gin-contrib/sse v0.1.0
	github.com/go-playground/locales v0.14.1
	github.com/go-playground/universal-translator v0.18.1
	github.com/go-playground/validator/v10 v10.15.0
	github.com/goccy/go-json v0.10.2
	github.com/json-iterator/go v1.1.12
	github.com/klauspost/cpuid/v2 v2.2.4
	github.com/leodido/go-urn v1.2.4
	github.com/mattn/go-isatty v0.0.19
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd
	github.com/modern-go/reflect2 v1.0.2
	github.com/pelletier/go-toml/v2 v2.0.8
	github.com/twitchyliquid64/golang-asm v0.15.1
	github.com/ugorji/go/codec v1.2.11
	golang.org/x/net v0.17.0
	golang.org/x/sys v0.13.0
	golang.org/x/text v0.13.0
	google.golang.org/protobuf v1.31.0
	gopkg.in/yaml.v3 v3.0.1
)