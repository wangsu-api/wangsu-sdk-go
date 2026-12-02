package reportpv

// This file is auto-generated, don't edit it. Thanks.
import (
  "github.com/alibabacloud-go/tea/tea"
)

type ReportDomainPvServiceRequest struct {
  // {"en":"Start time:
  // 1. Time format is yyyy-MM-dd,
  // 2. No bigger than the current time.
  // 3. Data in the last 2 years at most can be queried.", "zh_CN":"开始时间:
  // 1.时间格式为yyyy-MM-dd
  // 2.不能大于当前时间
  // 3.最多可获取最近2年内数据"}
  DateFrom *string `json:"dateFrom,omitempty" xml:"dateFrom,omitempty"`
  // {"en":"End time:
  // 1. The time format is yyyy-MM-dd
  // 2. End time should be greater than start time. If the end time is greater than current time, current time will be used.
  // 3. If both fields of dataFrom and dateTo are left empty, then data in the last 1day will be queried by default; if only one field is filled in and one is left empty, then exception will be occur.
  // 4. Allowable maximum time range for query: 31days, means the period between dateFrom to dateTo should not exceed 31days (can be adjusted by contacting technical support).", "zh_CN":"结束时间:
  // 
  // 1.时间格式yyyy-MM-dd
  // 2.结束时间需大于开始时间,结束时间如果大于当前时间,取当前时间
  // 3.dateFrom,dateTo二者都未传,默认查询过去的1天;如仅有一个未传,抛异常
  // 4.允许查询最大时间间隔31天:,即dateFrom和dateTo相差不能超过31天。（可联系技术支持调整）"}
  DateTo *string `json:"dateTo,omitempty" xml:"dateTo,omitempty"`
  // {"en":"Domain:
  // 1. The maximum number of domain is 20 by default (you can contact technical support for adjustment);
  // 2. Automatically filter out invalid domain (an illegal domain will be filtered, and the query result will only return the data of valid domains).", "zh_CN":"域名:
  // 
  // 1.可传递域名数量上限默认为20个（可联系技术支持调整）;
  // 2.自动过滤掉无效域名（如传递非法域名,会被过滤掉,查询结果只返回有效域名的数据）。"}
  Domain []*string `json:"domain,omitempty" xml:"domain,omitempty" type:"Repeated"`
}

func (s ReportDomainPvServiceRequest) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceRequest) GoString() string {
  return s.String()
}

func (s *ReportDomainPvServiceRequest) SetDateFrom(v string) *ReportDomainPvServiceRequest {
  s.DateFrom = &v
  return s
}

func (s *ReportDomainPvServiceRequest) SetDateTo(v string) *ReportDomainPvServiceRequest {
  s.DateTo = &v
  return s
}

func (s *ReportDomainPvServiceRequest) SetDomain(v []*string) *ReportDomainPvServiceRequest {
  s.Domain = v
  return s
}

type ReportDomainPvServiceResponse struct {
  // {"en":"request result status code", "zh_CN":"请求结果状态码"}
  Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
  // {"en":"Request result information", "zh_CN":"请求结果信息"}
  Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
  Date []*ReportDomainPvServiceResponseDate `json:"date,omitempty" xml:"date,omitempty" require:"true" type:"Repeated"`
}

func (s ReportDomainPvServiceResponse) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceResponse) GoString() string {
  return s.String()
}

func (s *ReportDomainPvServiceResponse) SetCode(v string) *ReportDomainPvServiceResponse {
  s.Code = &v
  return s
}

func (s *ReportDomainPvServiceResponse) SetMessage(v string) *ReportDomainPvServiceResponse {
  s.Message = &v
  return s
}

func (s *ReportDomainPvServiceResponse) SetDate(v []*ReportDomainPvServiceResponseDate) *ReportDomainPvServiceResponse {
  s.Date = v
  return s
}

type ReportDomainPvServiceResponseDate struct     {
  // {"en":"domain", "zh_CN":"域名"}
  Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
  DetailList []*ReportDomainPvServiceResponseDateDetailList `json:"detailList,omitempty" xml:"detailList,omitempty" require:"true" type:"Repeated"`
}

func (s ReportDomainPvServiceResponseDate) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceResponseDate) GoString() string {
  return s.String()
}

func (s *ReportDomainPvServiceResponseDate) SetDomain(v string) *ReportDomainPvServiceResponseDate {
  s.Domain = &v
  return s
}

func (s *ReportDomainPvServiceResponseDate) SetDetailList(v []*ReportDomainPvServiceResponseDateDetailList) *ReportDomainPvServiceResponseDate {
  s.DetailList = v
  return s
}

type ReportDomainPvServiceResponseDateDetailList struct     {
  // {"en":"timestamp, format is  yyyy-MM-dd HH:mm:ss, the first point of one day is yyyy-MM-dd 01:00:00, the last point of one day is yyyy-MM-dd 24:00:00,", "zh_CN":"时间,格式为yyyy-MM-dd HH:mm:ss,每一个时间片数据值代表的是前一个时间粒度范围内的数据值,一天开始的时间片是yyyy-MM-dd 01:00:00,最后一个时间片是yyyy-MM-dd 24:00:00。"}
  Timestamp *string `json:"timestamp,omitempty" xml:"timestamp,omitempty" require:"true"`
  // {"en":"PV count", "zh_CN":"PV数"}
  Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
}

func (s ReportDomainPvServiceResponseDateDetailList) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceResponseDateDetailList) GoString() string {
  return s.String()
}

func (s *ReportDomainPvServiceResponseDateDetailList) SetTimestamp(v string) *ReportDomainPvServiceResponseDateDetailList {
  s.Timestamp = &v
  return s
}

func (s *ReportDomainPvServiceResponseDateDetailList) SetValue(v string) *ReportDomainPvServiceResponseDateDetailList {
  s.Value = &v
  return s
}

type ReportDomainPvServicePaths struct {
}

func (s ReportDomainPvServicePaths) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServicePaths) GoString() string {
  return s.String()
}

type ReportDomainPvServiceParameters struct {
}

func (s ReportDomainPvServiceParameters) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceParameters) GoString() string {
  return s.String()
}

type ReportDomainPvServiceRequestHeader struct {
}

func (s ReportDomainPvServiceRequestHeader) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceRequestHeader) GoString() string {
  return s.String()
}

type ReportDomainPvServiceResponseHeader struct {
}

func (s ReportDomainPvServiceResponseHeader) String() string {
  return tea.Prettify(s)
}

func (s ReportDomainPvServiceResponseHeader) GoString() string {
  return s.String()
}




type QueryDomainUVRequest struct {
  // {"en":"Start date:
  //         1. The time format is yyyy-MM-ddTHH:mm:ss±HH:mm. Please note: ±HH:mm is the time zone offset, which can be adjusted according to your data needs, for example, +00:00 represents UTC time, +08:00 represents East 8th District, and -05:00 represents West 5th District. 2024-01-15T10:30:45+00:00 means UTC time January 15, 2024 10:30:45 AM;
  //         2. Not Greater Than The Current Time
  //         3. Data for the last six months (183 days) are available at most.", "zh_CN":"开始时间：
  //         1.时间格式为 yyyy-MM-ddTHH:mm:ss±HH:mm。请注意：±HH:mm 为时区偏移量，可根据您的数据需要进行调整，例如 +00:00 代表 UTC 时间，+08:00 代表东八区，-05:00 代表西五区。2024-01-15T10:30:45+00:00，表示UTC 时间 2024 年 1 月 15 日上午 10 点 30 分 45 秒；
  //         2.不能大于当前时间
  //         3.最多可获取最近半年（183天）的数据。"}
  DateFrom *string `json:"dateFrom,omitempty" xml:"dateFrom,omitempty"`
  // {"en":"End time:
  //         1. The time format is yyyy-MM-ddTHH:mm:ss±HH:mm. Please note: ±HH:mm is the time zone offset, which can be adjusted according to your data needs, for example, +00:00 represents UTC time, +08:00 represents East 8th District, and -05:00 represents West 5th District. 2024-01-15T10:30:45+00:00 means UTC time January 15, 2024 10:30:45 AM;
  //         2. The end time must be greater than the start time. if the end time is greater than the current time, take the current time.
  //         3. Date from, dateTo, neither passed, default query past 24 hours; If there is only one unsent, throw an exception
  //         4. Maximum time interval allowed for queries: 31 days, i.e. the difference between Date from and dateTo cannot exceed 31 days. (Could contact technical support adjustment)", "zh_CN":"结束时间：
  //         1.时间格式为 yyyy-MM-ddTHH:mm:ss±HH:mm。请注意：±HH:mm 为时区偏移量，可根据您的数据需要进行调整，例如 +00:00 代表 UTC 时间，+08:00 代表东八区，-05:00 代表西五区。2024-01-15T10:30:45+00:00，表示UTC 时间 2024 年 1 月 15 日上午 10 点 30 分 45 秒
  //         2.结束时间需大于开始时间，结束时间如果大于当前时间，取当前时间。
  //         3.dateFrom，dateTo二者都未传，默认查询过去的24小时；如仅有一个未传，抛异常
  //         4.允许查询最大时间间隔：31天，即dateFrom和dateTo相差不能超过31天。（可联系技术支持调整）"}
  DateTo *string `json:"dateTo,omitempty" xml:"dateTo,omitempty"`
  // {"en":"Data granularity
  //         1. Support 1h (1 hour granularity), 1d (1 day granularity);
  //         2. The default is 1h;", "zh_CN":"数据粒度
  //         1.支持1h（1小时粒度）、1d（1天粒度）；
  //         2.不传默认为1h；"}
  DataInterval *string `json:"dataInterval,omitempty" xml:"dataInterval,omitempty"`
  // {"en":"Domain name:
  //         1. The maximum number of TLDs is 20 by default (Technical Support Adjustment can be contacted);
  //         2. Automatic filtering invalid domain name (if pass illegal domain name, can be filtered, query result only returns the data of valid domain name).
  //         3. No default lookup of all domain names", "zh_CN":"域名：
  //         1.可传递域名数量上限默认为20个（可联系技术支持调整）；
  //         2.自动过滤掉无效域名（如传递非法域名，会被过滤，查询结果只返回有效域名的数据）。
  //         3.不传默认查全部域名"}
  Domain []*string `json:"domain,omitempty" xml:"domain,omitempty" type:"Repeated"`
}

func (s QueryDomainUVRequest) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVRequest) GoString() string {
  return s.String()
}

func (s *QueryDomainUVRequest) SetDateFrom(v string) *QueryDomainUVRequest {
  s.DateFrom = &v
  return s
}

func (s *QueryDomainUVRequest) SetDateTo(v string) *QueryDomainUVRequest {
  s.DateTo = &v
  return s
}

func (s *QueryDomainUVRequest) SetDataInterval(v string) *QueryDomainUVRequest {
  s.DataInterval = &v
  return s
}

func (s *QueryDomainUVRequest) SetDomain(v []*string) *QueryDomainUVRequest {
  s.Domain = v
  return s
}

type QueryDomainUVResponse struct {
  // {"en":"result", "zh_CN":"结果"}
  Result []*QueryDomainUVResponseResult `json:"result,omitempty" xml:"result,omitempty" require:"true" type:"Repeated"`
}

func (s QueryDomainUVResponse) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVResponse) GoString() string {
  return s.String()
}

func (s *QueryDomainUVResponse) SetResult(v []*QueryDomainUVResponseResult) *QueryDomainUVResponse {
  s.Result = v
  return s
}

type QueryDomainUVResponseResult struct     {
  // {"en":"Domain", "zh_CN":"域名"}
  Domain *string `json:"domain,omitempty" xml:"domain,omitempty" require:"true"`
  // {"en":"Peak Time", "zh_CN":"峰值时间"}
  PeakTime *string `json:"peakTime,omitempty" xml:"peakTime,omitempty" require:"true"`
  // {"en":"Peak value of UV", "zh_CN":"UV峰值"}
  PeakUV *string `json:"peakUV,omitempty" xml:"peakUV,omitempty" require:"true"`
  // {"en":"Total UV", "zh_CN":"UV总数"}
  TotalUV *string `json:"totalUV,omitempty" xml:"totalUV,omitempty" require:"true"`
  // {"en":"uvData", "zh_CN":"UV数"}
  UvData []*QueryDomainUVResponseResultUvData `json:"uvData,omitempty" xml:"uvData,omitempty" require:"true" type:"Repeated"`
}

func (s QueryDomainUVResponseResult) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVResponseResult) GoString() string {
  return s.String()
}

func (s *QueryDomainUVResponseResult) SetDomain(v string) *QueryDomainUVResponseResult {
  s.Domain = &v
  return s
}

func (s *QueryDomainUVResponseResult) SetPeakTime(v string) *QueryDomainUVResponseResult {
  s.PeakTime = &v
  return s
}

func (s *QueryDomainUVResponseResult) SetPeakUV(v string) *QueryDomainUVResponseResult {
  s.PeakUV = &v
  return s
}

func (s *QueryDomainUVResponseResult) SetTotalUV(v string) *QueryDomainUVResponseResult {
  s.TotalUV = &v
  return s
}

func (s *QueryDomainUVResponseResult) SetUvData(v []*QueryDomainUVResponseResultUvData) *QueryDomainUVResponseResult {
  s.UvData = v
  return s
}

type QueryDomainUVResponseResultUvData struct     {
  // {"en":"time
  //         1. When the data granularity of the query is 1h, the format is yyyy-MM-dd HH; Each time slice data value represents the data value in the previous time granularity range. The time slice at the beginning of the day is yyyy-MM-dd 01, and the last time slice is (yyyy-MM-dd+1) 00;
  //         2. When the data granularity of the query is 1d, the format is yyyy-MM-dd; Each time slice data value represents the value of the data for that date.
  //         3. Return the time slice contained in the start and end times.", "zh_CN":"时间
  //         1.查询的数据粒度为1h时，格式为yyyy-MM-dd HH；每一个时间片数据值代表的是前一个时间粒度范围内的数据值。一天开始的时间片是yyyy-MM-dd 01，最后一个时间片是（yyyy-MM-dd+1） 00；
  //         2.查询的数据粒度为1d时，格式为yyyy-MM-dd；每一个时间片数据值代表的该天内的数据值。
  //         3.返回开始时间和结束时间包含的时间片。"}
  Timestamp *string `json:"timestamp,omitempty" xml:"timestamp,omitempty" require:"true"`
  // {"en":"UV", "zh_CN":"UV数"}
  Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
}

func (s QueryDomainUVResponseResultUvData) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVResponseResultUvData) GoString() string {
  return s.String()
}

func (s *QueryDomainUVResponseResultUvData) SetTimestamp(v string) *QueryDomainUVResponseResultUvData {
  s.Timestamp = &v
  return s
}

func (s *QueryDomainUVResponseResultUvData) SetValue(v string) *QueryDomainUVResponseResultUvData {
  s.Value = &v
  return s
}

type QueryDomainUVPaths struct {
}

func (s QueryDomainUVPaths) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVPaths) GoString() string {
  return s.String()
}

type QueryDomainUVParameters struct {
}

func (s QueryDomainUVParameters) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVParameters) GoString() string {
  return s.String()
}

type QueryDomainUVRequestHeader struct {
}

func (s QueryDomainUVRequestHeader) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVRequestHeader) GoString() string {
  return s.String()
}

type QueryDomainUVResponseHeader struct {
}

func (s QueryDomainUVResponseHeader) String() string {
  return tea.Prettify(s)
}

func (s QueryDomainUVResponseHeader) GoString() string {
  return s.String()
}




