package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type SetAICrawlerSwitchRequest struct {
	// {"en":"Domain","zh_CN":"域名"}
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
	// {"en":"Switch state: ON=Enable; OFF=Disable","zh_CN":"开关状态：ON=开启; OFF=关闭","exampleValue":"ON;OFF"}
	Enable *string `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
}

func (s SetAICrawlerSwitchRequest) String() string {
	return tea.Prettify(s)
}

func (s SetAICrawlerSwitchRequest) GoString() string {
	return s.String()
}

func (s *SetAICrawlerSwitchRequest) SetDomain(v string) *SetAICrawlerSwitchRequest {
	s.Domain = &v
	return s
}

func (s *SetAICrawlerSwitchRequest) SetEnable(v string) *SetAICrawlerSwitchRequest {
	s.Enable = &v
	return s
}

type SetAICrawlerSwitchResponse struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_retCodeEnum","en":"Status code. For error details, refer to the error codes.","zh_CN":"请参照错误码。"}
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// {"en":"Description.","zh_CN":"描述信息。"}
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// {"en":"Data.","zh_CN":"出参数据。"}
	Data *bool `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

func (s SetAICrawlerSwitchResponse) String() string {
	return tea.Prettify(s)
}

func (s SetAICrawlerSwitchResponse) GoString() string {
	return s.String()
}

func (s *SetAICrawlerSwitchResponse) SetCode(v string) *SetAICrawlerSwitchResponse {
	s.Code = &v
	return s
}

func (s *SetAICrawlerSwitchResponse) SetMsg(v string) *SetAICrawlerSwitchResponse {
	s.Msg = &v
	return s
}

func (s *SetAICrawlerSwitchResponse) SetData(v bool) *SetAICrawlerSwitchResponse {
	s.Data = &v
	return s
}
