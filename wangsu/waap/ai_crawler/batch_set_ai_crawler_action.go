package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type BatchSetAICrawlerActionRequest struct {
	// {"en":"Domain","zh_CN":"域名"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_aiBotsSubCategory","en":"Bot name list","zh_CN":"爬虫名称列表"}
	BotNameList []*string `json:"botNameList,omitempty" xml:"botNameList,omitempty" require:"true" type:"Repeated"`
	// {"en":"AI Bots action.\nNO_USE: Not Used.\nLOG: Log.\nBLOCK: Deny.\nACCEPT: Release.","zh_CN":"AI Bots处理动作。\nNO_USE：不使用。\nLOG：监控。\nBLOCK：拦截。\nACCEPT：放行。"}
	Action *string `json:"action,omitempty" xml:"action,omitempty" require:"true"`
}

func (s BatchSetAICrawlerActionRequest) String() string {
	return tea.Prettify(s)
}

func (s BatchSetAICrawlerActionRequest) GoString() string {
	return s.String()
}

func (s *BatchSetAICrawlerActionRequest) SetDomain(v string) *BatchSetAICrawlerActionRequest {
	s.Domain = &v
	return s
}

func (s *BatchSetAICrawlerActionRequest) SetBotNameList(v []*string) *BatchSetAICrawlerActionRequest {
	s.BotNameList = v
	return s
}

func (s *BatchSetAICrawlerActionRequest) SetAction(v string) *BatchSetAICrawlerActionRequest {
	s.Action = &v
	return s
}

type BatchSetAICrawlerActionResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data *bool `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

func (s BatchSetAICrawlerActionResponse) String() string {
	return tea.Prettify(s)
}

func (s BatchSetAICrawlerActionResponse) GoString() string {
	return s.String()
}

func (s *BatchSetAICrawlerActionResponse) SetCode(v string) *BatchSetAICrawlerActionResponse {
	s.Code = &v
	return s
}

func (s *BatchSetAICrawlerActionResponse) SetMsg(v string) *BatchSetAICrawlerActionResponse {
	s.Msg = &v
	return s
}

func (s *BatchSetAICrawlerActionResponse) SetData(v bool) *BatchSetAICrawlerActionResponse {
	s.Data = &v
	return s
}
