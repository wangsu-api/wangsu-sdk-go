package ai_crawler

import "github.com/alibabacloud-go/tea/tea"

type RequestHeader struct {
	// {"dictionary":"belong=WAAP-MS-Ext|dict=waap_serviceType","en":"Security service type. Specify a service type when multiple security services are used.","zh_CN":"安全服务类型。有使用多个不同的安全服务时，需要填写具体的服务类型。"}
	ServiceType *string `json:"serviceType,omitempty" xml:"serviceType,omitempty"`
	// {"defaultValue":"GMT+8","en":"Time zone for report data. Use the GMT±N format, where N ranges from -12 to 12. For example, GMT-7 or GMT+8. If this parameter is not specified, GMT+8 is used by default.","zh_CN":"报表数据的时区。请使用GMT±N格式，其中N的取值范围为-12至12，例如GMT-7或GMT+8。未传递该参数时，默认使用GMT+8时区。"}
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// {"defaultValue":"en","en":"The language of response data, default value: en.zh_CN: Chineseen: English","zh_CN":"返回内容的语言版本，默认值: en。zh_CN：中文en：英文","exampleValue":"zh_CN,en"}
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
}

func (s RequestHeader) String() string {
	return tea.Prettify(s)
}

func (s RequestHeader) GoString() string {
	return s.String()
}

func (s *RequestHeader) SetServiceType(v string) *RequestHeader {
	s.ServiceType = &v
	return s
}

func (s *RequestHeader) SetTimezone(v string) *RequestHeader {
	s.Timezone = &v
	return s
}

func (s *RequestHeader) SetLanguage(v string) *RequestHeader {
	s.Language = &v
	return s
}

type Paths struct {
}

func (s Paths) String() string {
	return tea.Prettify(s)
}

func (s Paths) GoString() string {
	return s.String()
}

type Parameters struct {
}

func (s Parameters) String() string {
	return tea.Prettify(s)
}

func (s Parameters) GoString() string {
	return s.String()
}

type ResponseHeader struct {
}

func (s ResponseHeader) String() string {
	return tea.Prettify(s)
}

func (s ResponseHeader) GoString() string {
	return s.String()
}
