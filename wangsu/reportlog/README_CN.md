# Wangsu SDK for Go

文档提供了使用 Wangsu SDK for Go 的文档。

## SDK 安装（推荐）

```bash
go get github.com/wangsu-api/wangsu-sdk-go
```

## 示例用法

该 SDK 使用 AKSK（访问密钥/秘密密钥）认证。按如下方式配置您的凭据：

```go
package main

import (
    "github.com/wangsu-api/wangsu-sdk-go/wangsu/common/auth"
    "github.com/wangsu-api/wangsu-sdk-go/wangsu/reportlog"
    "log"
)

func main() {
    // 参考本文档最后的API列表，修改一下对应的{ActionName}、Method、Uri
    request := &reportlog.{ActionName}Request{}

    // Configure authentication
    var config auth.AkskConfig
    config.AccessKey = "YOUR_ACCESS_KEY"
    config.SecretKey = "YOUR_SECRET_KEY"
    config.Uri = "/your/api/path"
    config.Method = "HTTP_METHOD"  // GET, POST, PUT, DELETE, etc.

    // Create response object and make API call
    response := &reportlog.{ActionName}Response{}
    _, err := auth.Invoke(config, request, response)

    // Handle response
    if err != nil {
        log.Printf("error: %s\n", err)
        return
    }

    log.Printf("response body: %s\n", response.String())
}
```

## 错误处理

始终检查 API 调用返回的错误：

```go
_, err := auth.Invoke(config, request, response)
if err != nil {
    log.Printf("error: %s\n", err)
    // Handle the error appropriately
    return
}
```

## API列表
有关详细的 API 文档和可用方法，请参阅[官方 Wangsu API 文档](https://www.wangsu.com/document/api-doc/Overview?productType=all)。

| ActionName | description | client_methods | uri |
| --- | --- | --- | --- |
| Queryccllogs | 查询CC攻击详情 | POST | /soc/api/LogManagement/queryCCAttackLogs |
| Getbotattackincidentlogdata | 获取Bot事件日志数据 | POST | /api/bot/report/event-log |
| GetNgRelayAppserviceIp | 提供给ng cdn 组件来查询ng父应用白名单ip段情况 | POST | /api/GetNgRelayAppserviceIp |
| GetNgRelayWhiteIp | 查询task上ng中转方案白名单ip段 | POST | /api/GetNgRelayWhiteIp |
| Checkiswhiteip | 本接口用于补充是否CDN加速ip 查询的功能。主要是 提供给客户检查某个ip，是否是真实给客户提供加速的ip<br>工作原理：<br>1 技术支持在task上为客户配置白名单并生成api地址和参数<br>2 客户通过w+ api请求转发到task的api地址，查询指定的ip是否是实在在用的 cdn加速ip，如果是返回ip:yes,否返回ip:no | GET | /task/api/customers/whitelist-check |