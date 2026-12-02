package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type SetAiCrawlerActionRequest struct {
	// {"en":"Domain","zh_CN":"域名"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_aiBotsSubCategory","en":"Bot name","zh_CN":"爬虫名称"}
	BotName *string `json:"botName,omitempty" xml:"botName,omitempty" require:"true"`
	// {"en":"AI Bots action.\nNO_USE: Not Used.\nLOG: Log.\nBLOCK: Deny.\nACCEPT: Release.","zh_CN":"AI Bots处理动作。\nNO_USE：不使用。\nLOG：监控。\nBLOCK：拦截。\nACCEPT：放行。","exampleValue":"NO_USE;LOG;ACCEPT;BLOCK"}
	Action *string `json:"action,omitempty" xml:"action,omitempty" require:"true"`
}

func (s SetAiCrawlerActionRequest) String() string {
	return tea.Prettify(s)
}

func (s SetAiCrawlerActionRequest) GoString() string {
	return s.String()
}

func (s *SetAiCrawlerActionRequest) SetDomain(v string) *SetAiCrawlerActionRequest {
	s.Domain = &v
	return s
}

func (s *SetAiCrawlerActionRequest) SetBotName(v string) *SetAiCrawlerActionRequest {
	s.BotName = &v
	return s
}

func (s *SetAiCrawlerActionRequest) SetAction(v string) *SetAiCrawlerActionRequest {
	s.Action = &v
	return s
}

type SetAiCrawlerActionResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data *bool `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

func (s SetAiCrawlerActionResponse) String() string {
	return tea.Prettify(s)
}

func (s SetAiCrawlerActionResponse) GoString() string {
	return s.String()
}

func (s *SetAiCrawlerActionResponse) SetCode(v string) *SetAiCrawlerActionResponse {
	s.Code = &v
	return s
}

func (s *SetAiCrawlerActionResponse) SetMsg(v string) *SetAiCrawlerActionResponse {
	s.Msg = &v
	return s
}

func (s *SetAiCrawlerActionResponse) SetData(v bool) *SetAiCrawlerActionResponse {
	s.Data = &v
	return s
}
