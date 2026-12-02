# Wangsu SDK for Go

This README provides documentation for using the Wangsu SDK for Go.

## SDK Installation(Recommended)

```bash
go get github.com/wangsu-api/wangsu-sdk-go
```


## Example Usage

The SDK uses AKSK (Access Key/Secret Key) authentication. Configure your credentials as follows:

```go
package main

import (
    "github.com/wangsu-api/wangsu-sdk-go/wangsu/common/auth"
    "github.com/wangsu-api/wangsu-sdk-go/wangsu/csrmanage"
    "log"
)

func main() {
	// Refer to the API list at the end of this document and modify the corresponding {ActionName}, Method, and Uri
    request := &csrmanage.{ActionName}Request{}

    // Configure authentication
    var config auth.AkskConfig
    config.AccessKey = "YOUR_ACCESS_KEY"
    config.SecretKey = "YOUR_SECRET_KEY"
    config.Uri = "/your/api/path"
    config.Method = "HTTP_METHOD"  // GET, POST, PUT, DELETE, etc.

    // Create response object and make API call
    response := &csrmanage.{ActionName}Response{}
    _, err := auth.Invoke(config, request, response)

    // Handle response
    if err != nil {
        log.Printf("error: %s\n", err)
        return
    }

    log.Printf("response body: %s\n", response.String())
}
```

## Error Handling

Always check for errors returned by the API calls:

```go
_, err := auth.Invoke(config, request, response)
if err != nil {
    log.Printf("error: %s\n", err)
    // Handle the error appropriately
    return
}
```

## API List
For detailed API documentation and available methods, please refer to the [official Wangsu API documentation](https://www.wangsu.com/document/api-doc/Overview?productType=all).

| ActionName | enDescription | client_methods | uri |
| --- | --- | --- | --- |
| CreateTheCsr | add csr record | POST | /api/csr-manage/csr |
| DeleteCsrRecord | Delete CSR file.<br>Please refer to the example for calling method.<br> | DELETE | /api/csr-manage/csr/* |
| QueryCsrService | This interface is used to retrieve the detailed information of a single CSR based on its CSR ID. Users need to provide a CSR ID as a path parameter, and the system will return detailed attributes such as the CSR's creation time, modification time, main domain, backup domain list, key algorithm, key length, and CSR content. | GET | /api/csr-manage/csr/* |
| QueryCsrList | query csr list | GET | /api/csr-manage/list |
| Updatecsr | This API is used to update a specified CSR (Certificate Signing Request) record. Users must provide the CSR name and can optionally add comments. | PUT | /api/csr-manage/update/csr/* |