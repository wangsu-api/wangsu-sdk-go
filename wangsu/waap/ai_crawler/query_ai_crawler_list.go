package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type QueryAICrawlerListRequest struct {
	// {"en":"The domain for which AI crawler control configurations are queried.","zh_CN":"需要查询 AI 爬虫管控配置的域名。"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// {"en":"Action filter list.\nNO_USE: Not Used.\nLOG: Log.\nBLOCK: Deny.\nACCEPT: Release.","zh_CN":"处置动作筛选列表。\nNO_USE：不使用。\nLOG：监控。\nBLOCK：拦截。\nACCEPT：放行。","exampleValue":"NO_USE;LOG;ACCEPT;BLOCK"}
	ActionList []*string `json:"actionList,omitempty" xml:"actionList,omitempty" type:"Repeated"`
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_aiBotsCategory","en":"Bot category filter list.","zh_CN":"爬虫类别筛选列表。"}
	BotCategoryList []*string `json:"botCategoryList,omitempty" xml:"botCategoryList,omitempty" type:"Repeated"`
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_aiBotsSubCategory","en":"Bot name filter list.","zh_CN":"爬虫名称筛选列表。"}
	BotNameList []*string `json:"botNameList,omitempty" xml:"botNameList,omitempty" type:"Repeated"`
}

func (s QueryAICrawlerListRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAICrawlerListRequest) GoString() string {
	return s.String()
}

func (s *QueryAICrawlerListRequest) SetDomain(v string) *QueryAICrawlerListRequest {
	s.Domain = &v
	return s
}

func (s *QueryAICrawlerListRequest) SetActionList(v []*string) *QueryAICrawlerListRequest {
	s.ActionList = v
	return s
}

func (s *QueryAICrawlerListRequest) SetBotCategoryList(v []*string) *QueryAICrawlerListRequest {
	s.BotCategoryList = v
	return s
}

func (s *QueryAICrawlerListRequest) SetBotNameList(v []*string) *QueryAICrawlerListRequest {
	s.BotNameList = v
	return s
}

type QueryAICrawlerListResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data []*QueryAICrawlerListResponseData `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Repeated"`
}

func (s QueryAICrawlerListResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAICrawlerListResponse) GoString() string {
	return s.String()
}

func (s *QueryAICrawlerListResponse) SetCode(v string) *QueryAICrawlerListResponse {
	s.Code = &v
	return s
}

func (s *QueryAICrawlerListResponse) SetMsg(v string) *QueryAICrawlerListResponse {
	s.Msg = &v
	return s
}

func (s *QueryAICrawlerListResponse) SetData(v []*QueryAICrawlerListResponseData) *QueryAICrawlerListResponse {
	s.Data = v
	return s
}

type QueryAICrawlerListResponseData struct {
	// {"en":"Record ID","zh_CN":"记录 ID"}
	Id *string `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// {"en":"Bot name","zh_CN":"爬虫名称"}
	BotName *string `json:"botName,omitempty" xml:"botName,omitempty" require:"true"`
	// {"en":"Bot category","zh_CN":"爬虫类别"}
	BotCategory *string `json:"botCategory,omitempty" xml:"botCategory,omitempty" require:"true"`
	// {"en":"Current action: \nNO_USE: Not Used.\nLOG: Log.\nBLOCK: Deny.\nACCEPT: Release.","zh_CN":"当前处置动作：\nNO_USE：不使用;\nLOG：监控;\nBLOCK：拦截;\nACCEPT：放行","exampleValue":"NO_USE;LOG;ACCEPT;BLOCK"}
	Action *string `json:"action,omitempty" xml:"action,omitempty" require:"true"`
}

func (s QueryAICrawlerListResponseData) String() string {
	return tea.Prettify(s)
}

func (s QueryAICrawlerListResponseData) GoString() string {
	return s.String()
}

func (s *QueryAICrawlerListResponseData) SetId(v string) *QueryAICrawlerListResponseData {
	s.Id = &v
	return s
}

func (s *QueryAICrawlerListResponseData) SetBotName(v string) *QueryAICrawlerListResponseData {
	s.BotName = &v
	return s
}

func (s *QueryAICrawlerListResponseData) SetBotCategory(v string) *QueryAICrawlerListResponseData {
	s.BotCategory = &v
	return s
}

func (s *QueryAICrawlerListResponseData) SetAction(v string) *QueryAICrawlerListResponseData {
	s.Action = &v
	return s
}
