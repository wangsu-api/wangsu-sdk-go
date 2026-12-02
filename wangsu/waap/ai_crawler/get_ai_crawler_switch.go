package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type GetAICrawlerSwitchRequest struct {
	// {"en":"Domain","zh_CN":"域名"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
}

func (s GetAICrawlerSwitchRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerSwitchRequest) GoString() string {
	return s.String()
}

func (s *GetAICrawlerSwitchRequest) SetDomain(v string) *GetAICrawlerSwitchRequest {
	s.Domain = &v
	return s
}

type GetAICrawlerSwitchResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data *GetAICrawlerSwitchResponseData `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Struct"`
}

func (s GetAICrawlerSwitchResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerSwitchResponse) GoString() string {
	return s.String()
}

func (s *GetAICrawlerSwitchResponse) SetCode(v string) *GetAICrawlerSwitchResponse {
	s.Code = &v
	return s
}

func (s *GetAICrawlerSwitchResponse) SetMsg(v string) *GetAICrawlerSwitchResponse {
	s.Msg = &v
	return s
}

func (s *GetAICrawlerSwitchResponse) SetData(v *GetAICrawlerSwitchResponseData) *GetAICrawlerSwitchResponse {
	s.Data = v
	return s
}

type GetAICrawlerSwitchResponseData struct {
	// {"en":"Current switch state: ON=Enabled; OFF=Disabled","zh_CN":"当前开关状态：ON=开启; OFF=关闭","exampleValue":"ON;OFF"}
	Enable *string `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
}

func (s GetAICrawlerSwitchResponseData) String() string {
	return tea.Prettify(s)
}

func (s GetAICrawlerSwitchResponseData) GoString() string {
	return s.String()
}

func (s *GetAICrawlerSwitchResponseData) SetEnable(v string) *GetAICrawlerSwitchResponseData {
	s.Enable = &v
	return s
}
