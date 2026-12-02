package ai_crawler

import (
	"errors"
	common2 "github.com/wangsu-api/wangsu-sdk-go/wangsu/common"
	"github.com/wangsu-api/wangsu-sdk-go/wangsu/common/auth"
)

type Client struct {
	common2.Client
}

func NewClient(credential common2.CredentialIface, httpProfile common2.HttpProfileIface) (client *Client, err error) {
	client = &Client{}
	client.WithCredential(credential)
	client.WithHttpProfile(httpProfile)
	return
}

func (c *Client) SetAICrawlerSwitch(request *SetAICrawlerSwitchRequest) (requestId string, response *SetAICrawlerSwitchResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp SetAICrawlerSwitchResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/set-ai-crawler-switch", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}

func (c *Client) GetAICrawlerSwitch(request *GetAICrawlerSwitchRequest) (requestId string, response *GetAICrawlerSwitchResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp GetAICrawlerSwitchResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/get-ai-crawler-switch", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}

func (c *Client) SetAiCrawlerAction(request *SetAiCrawlerActionRequest) (requestId string, response *SetAiCrawlerActionResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp SetAiCrawlerActionResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/set-ai-crawler-action", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}

func (c *Client) BatchSetAICrawlerAction(request *BatchSetAICrawlerActionRequest) (requestId string, response *BatchSetAICrawlerActionResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp BatchSetAICrawlerActionResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/batch-set-ai-crawler-action", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}

func (c *Client) QueryAICrawlerList(request *QueryAICrawlerListRequest) (requestId string, response *QueryAICrawlerListResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp QueryAICrawlerListResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/get-ai-crawler-list", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}

func (c *Client) GetAICrawlerControlStatusOverview(request *GetAICrawlerControlStatusOverviewRequest) (requestId string, response *GetAICrawlerControlStatusOverviewResponse, err error) {
	if request == nil {
		return "", nil, errors.New("request is required")
	}
	if c.GetCredential() == nil {
		return "", nil, errors.New("credential is required")
	}

	var resp GetAICrawlerControlStatusOverviewResponse
	config := auth.NewAkskConfig(c.GetCredential(), c.GetHttpProfile(), "/api/v1/security-policy/ai-crawler/get-ai-crawler-status", "POST")

	requestId, err = auth.Invoke(config, request, &resp)
	if err != nil {
		return "", nil, err
	}

	return requestId, &resp, nil
}
