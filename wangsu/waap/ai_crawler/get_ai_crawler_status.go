package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type GetAICrawlerControlStatusOverviewRequest struct {
	// {"en":"Domain","zh_CN":"域名"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
}

func (s GetAICrawlerControlStatusOverviewRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerControlStatusOverviewRequest) GoString() string {
	return s.String()
}

func (s *GetAICrawlerControlStatusOverviewRequest) SetDomain(v string) *GetAICrawlerControlStatusOverviewRequest {
	s.Domain = &v
	return s
}

type GetAICrawlerControlStatusOverviewResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data *GetAICrawlerControlStatusOverviewResponseData `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Struct"`
}

func (s GetAICrawlerControlStatusOverviewResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerControlStatusOverviewResponse) GoString() string {
	return s.String()
}

func (s *GetAICrawlerControlStatusOverviewResponse) SetCode(v string) *GetAICrawlerControlStatusOverviewResponse {
	s.Code = &v
	return s
}

func (s *GetAICrawlerControlStatusOverviewResponse) SetMsg(v string) *GetAICrawlerControlStatusOverviewResponse {
	s.Msg = &v
	return s
}

func (s *GetAICrawlerControlStatusOverviewResponse) SetData(v *GetAICrawlerControlStatusOverviewResponseData) *GetAICrawlerControlStatusOverviewResponse {
	s.Data = v
	return s
}

type GetAICrawlerControlStatusOverviewResponseData struct {
	// {"en":"Not Used Action Count","zh_CN":"不使用动作 数量"}
	NoUseCount *int `json:"noUseCount,omitempty" xml:"noUseCount,omitempty" require:"true"`
	// {"en":"LOG Action Count","zh_CN":"监控动作 数量"}
	LogCount *int `json:"logCount,omitempty" xml:"logCount,omitempty" require:"true"`
	// {"en":"Release Action Count","zh_CN":"放行动作 数量"}
	AcceptCount *int `json:"acceptCount,omitempty" xml:"acceptCount,omitempty" require:"true"`
	// {"en":"Deny Action Count","zh_CN":"拦截动作 数量"}
	BlockCount *int `json:"blockCount,omitempty" xml:"blockCount,omitempty" require:"true"`
}

func (s GetAICrawlerControlStatusOverviewResponseData) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerControlStatusOverviewResponseData) GoString() string {
	return s.String()
}

func (s *GetAICrawlerControlStatusOverviewResponseData) SetNoUseCount(v int) *GetAICrawlerControlStatusOverviewResponseData {
	s.NoUseCount = &v
	return s
}

func (s *GetAICrawlerControlStatusOverviewResponseData) SetLogCount(v int) *GetAICrawlerControlStatusOverviewResponseData {
	s.LogCount = &v
	return s
}

func (s *GetAICrawlerControlStatusOverviewResponseData) SetAcceptCount(v int) *GetAICrawlerControlStatusOverviewResponseData {
	s.AcceptCount = &v
	return s
}

func (s *GetAICrawlerControlStatusOverviewResponseData) SetBlockCount(v int) *GetAICrawlerControlStatusOverviewResponseData {
	s.BlockCount = &v
	return s
}
