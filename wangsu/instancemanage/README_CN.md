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
    "github.com/wangsu-api/wangsu-sdk-go/wangsu/instancemanage"
    "log"
)

func main() {
    // 参考本文档最后的API列表，修改一下对应的{ActionName}、Method、Uri
    request := &instancemanage.{ActionName}Request{}

    // Configure authentication
    var config auth.AkskConfig
    config.AccessKey = "YOUR_ACCESS_KEY"
    config.SecretKey = "YOUR_SECRET_KEY"
    config.Uri = "/your/api/path"
    config.Method = "HTTP_METHOD"  // GET, POST, PUT, DELETE, etc.

    // Create response object and make API call
    response := &instancemanage.{ActionName}Response{}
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
| Vmpremoveinstance | 销毁指定的实例，支持批量销毁。销毁后实例所使用的物理资源都将被回收，包括磁盘及快照，相关数据全部丢失且永久不可恢复。<br>执行后可再次调用查询实例接口，确认实例是否成功删除。 | POST | /vmp/servers/delete |
| Vmpqueryinstance | 查询某个客户拥有的实例。 | GET | /vmp/servers |
| Vmpinstanceoperation | 假如您发现某个实例不能正常使用（如可以ping但不能登录），可调用该接口尝试强制重启该机器。强制重启等同于传统服务器的断电重启，可能丢失实例操作系统中未写入磁盘的数据。正常关机就是普通shutdown操作。该接口调用成功后需再调用实例查询接口，确认实例的最新状态，以验证是否重启成功。 | POST | /vmp/servers/*/action |
| Vmpcreateinstance | 通过该接口您可以在某个区域申请创建指定规格的云主机实例，实例创建完毕之后，可通过使用实例查询接口获得实例的最新状态。<br>1）如果虚拟机需要使用内网网络并且未指定节点名称，则一次请求的虚拟机都将调度到同一个Cluster（只支持Cluster内的内网互通），非同一次请求的虚拟机无法保证虚拟机间内网互通，因为可能调度到不同的Cluster。不同节点、区域、省份或运营商的虚拟机间不支持内网互通，因为他们必定被调度到不同的Cluster。<br>2）如果创建请求携带了cidr的参数，则要求节点上或者没有虚拟机（可以是创建过但是都销毁了）或者已有虚拟机的cidr与当前请求一致，这样的节点才能创建虚拟机，如果找不到这样的节点，则虚拟机创建失败。如果不指定privateIPv4，cidr的第一个ip地址默认不会分配给虚拟机。例如，cidr=192.168.10.129/25，则虚拟机的ip分配范围从192.168.10.130开始，除非指定参数privateIPv4=192.168.10.129，才能创建ip为129的虚拟机。<br>3）如果请求参数中携带的是裸机模板，则表示创建裸机实例，此时不支持内网、不支持ipv6。 | POST | /vmp/servers |
| Editinstance | 用于修改实例信息，当前仅支持实例名称修改。 | PUT | /vmp/servers |
| Instanceipv6management | 为存量云主机实例分配/移除IPv6地址，裸机实例不支持。<br>分配ipv6说明：<br>1）action= ALLOCATION；<br>2）主机状态必须为运行或停机，主机所在节点必须支持IPv6；<br>3）如果主机当前已存在ipv6则接口会直接返回已有ipv6地址。<br>移除ipv6说明：<br>1）action= REMOVE；<br>2）主机状态必须为运行或停机。 | POST | /vmp/servers/ipv6 |
| Instancediskscaling | 支持实例在线添加磁盘。 | POST | /vmp/servers/attachDisk |
| Manageinstancetags | 管理云主机实例标签，支持修改或删除实例标签。 | PUT | /vmp/server-tags |
| Convertfreetypeinstancetochargetype | 对指定的免费实例进行转正，避免免费实例过期被删除，支持批量转正。转正后实例将转为计费实例。 | POST | /vmp/servers/charge |
| Instancereplaceip | 更换虚拟机ip，支持多ip同时更换 | PUT | /vmp/servers/ipReplace |
| InstanceRebuild | 通过该接口可以对已创建的实例进行重装系统 | POST | /vmp/servers/rebuild |
| Createdeployment | 创建一个容器组 | POST | /api/ecci/v1/deployments |
| Getecciinstance | 获取容器实例详情 | GET | /api/ecci/v1/instances/* |
| Updateecciinstance | 更新一个容器实例 | PUT | /api/ecci/v1/instances/* |
| Deleteecciinstance | 删除一个容器实例 | DELETE | /api/ecci/v1/instances/* |
| Getecciinstancelist | 获取容器实例列表 | GET | /api/ecci/v1/instances |
| Getclusterlist | 获取集群列表 | GET | /api/ecci/v1/clusters |
| Gettoken | 获取认证token | GET | /api/ecci/v1/token |
| Createephoneinstance | 通过该接口可以在某个区域申请创建指定规格的云手机实例。 | POST | /ephone/instances/create |
| Manageephoneinstance | 操作指定的边缘云手机实例，包括边缘云手机删除、重启和一键新机等操作。注意，重启可能丢失边缘云手机实例中未写入磁盘的数据，或者一键新机会丢失云边缘手机实例中所有的磁盘数据。 | POST | /ephone/instances/action |
| Queryinstancelist | 查询指定的边缘云手机实例接口。 | GET | /ephone/instances/list |
| Instancebandwidthaggregationquery | 虚机带宽汇总查询接口,用户查询虚拟机在一个时段内的总流量，已销毁的实例不支持查询。<br>单位为MB，其中extTrafficIn：外网流入流量汇总值，extTrafficOut：外网流出流量汇总值 | GET | /vmp/servers/bandwidth_aggregation |
| Querygps | 查询云手机实例的坐标信息。 | GET | /ephone/instances/gps |
| Runephoneadbshell | 通过该接口可以在云手机实例中执行 adb shell 命令 | POST | /ephone/instances/adbshell |
| Screenshotephoneinstance | 指定云手机实例进行截屏。 | POST | /ephone/instances/screenshot |
| Vmpinstancebandwidth5minquery | 查询实例单机5分钟粒度带宽数据，支持查询已销毁实例的带宽数据。 | GET | /vmp/servers/bandwidth_5_minutes |
| Settrafficlimit | 该接口用于设置实例的自然月流量上限，用户可以通过指定实例ID来设置单台实例的流量上限。自然月为当月1日至当月最后一天，通过限制流量上限，避免使用量超出订单用量。 | PUT | /vmp/servers/trafficLimit |
| Lechcreateinstance | 通过该接口您可以在某个区域申请创建指定规格的云主机实例，实例创建完毕之后，可通过使用实例查询接口获得实例的最新状态。<br>1）如果虚拟机需要使用内网网络并且未指定节点名称，则一次请求的虚拟机都将调度到同一个Cluster（只支持Cluster内的内网互通），非同一次请求的虚拟机无法保证虚拟机间内网互通，因为可能调度到不同的Cluster。不同节点、区域、省份或运营商的虚拟机间不支持内网互通，因为他们必定被调度到不同的Cluster。<br>2）如果创建请求携带了cidr的参数，则要求节点上或者没有虚拟机（可以是创建过但是都销毁了）或者已有虚拟机的cidr与当前请求一致，这样的节点才能创建虚拟机，如果找不到这样的节点，则虚拟机创建失败。如果不指定privateIPv4，cidr的第一个ip地址默认不会分配给虚拟机。例如，cidr=192.168.10.129/25，则虚拟机的ip分配范围从192.168.10.130开始，除非指定参数privateIPv4=192.168.10.129，才能创建ip为129的虚拟机。 | POST | /lech/servers |
| Lechqueryinstance | 查询某个客户拥有的实例。 | GET | /lech/servers |
| Lechinstancerebuild | 通过该接口可以对已创建的实例进行重装系统 | POST | /lech/servers/rebuild |
| Lechremoveinstance | 销毁指定的实例，支持批量销毁。销毁后实例所使用的物理资源都将被回收，包括磁盘及快照，相关数据全部丢失且永久不可恢复。<br>执行后可再次调用查询实例接口，确认实例是否成功删除。 | POST | /lech/servers/delete |
| Lechinstancereplaceip | 更换虚拟机ip，支持多ip同时更换 | PUT | /lech/servers/ipReplace |
| Lechsettrafficlimit | 设置实例流量上限 | PUT | /lech/servers/trafficLimit |
| Lecheditinstance | 用于修改实例信息，当前仅支持实例名称修改。 | PUT | /lech/servers |
| Lechinstanceoperation | 假如您发现某个实例不能正常使用（如可以ping但不能登录），可调用该接口尝试强制重启该机器。强制重启等同于传统服务器的断电重启，可能丢失实例操作系统中未写入磁盘的数据。正常关机就是普通shutdown操作。该接口调用成功后需再调用实例查询接口，确认实例的最新状态，以验证是否重启成功。 | POST | /lech/servers/*/action |
| Lechinstanceipv6management | 为存量云主机实例分配/移除IPv6地址，裸机实例不支持。<br>分配ipv6说明：<br>1）action= ALLOCATION；<br>2）主机状态必须为运行或停机，主机所在节点必须支持IPv6；<br>3）如果主机当前已存在ipv6则接口会直接返回已有ipv6地址。<br>移除ipv6说明：<br>1）action= REMOVE；<br>2）主机状态必须为运行或停机。 | POST | /lech/servers/ipv6 |
| Lechinstancediskscaling | 支持实例在线添加磁盘。 | POST | /lech/servers/attachDisk |
| Lechinstancebandwidth5minquery | 查询实例单机5分钟粒度带宽数据 | GET | /lech/servers/bandwidth_5_minutes |
| Lechinstancebandwidthaggregationquery | 虚机带宽汇总查询接口,用户查询虚拟机在一个时段内的总流量，单位为MB，其中extTrafficIn：外网流入流量汇总值，extTrafficOut：外网流出流量汇总值 | GET | /lech/servers/bandwidth_aggregation |
| Lechconvertfreetypeinstancetochargetype | 对指定的免费实例进行转正，避免免费实例过期被删除，支持批量转正。转正后实例将转为计费实例。 | POST | /lech/servers/charge |