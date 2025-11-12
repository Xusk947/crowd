package mcp_discovery

import (
	"strings"

	db "fiber-di-server-template/db/gen/queries.go"
	"fiber-di-server-template/internal/server/core"
)

func matchesQuery(api db.GetApisRow, query string) bool {
	if strings.Contains(strings.ToLower(api.Name), query) {
		return true
	}
	if strings.Contains(strings.ToLower(api.Description), query) {
		return true
	}
	for _, tag := range api.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

func convertAPIDetailToMap(apiDetail *core.APIDetail) map[string]interface{} {
	result := map[string]interface{}{
		"id":          apiDetail.API.ID,
		"name":        apiDetail.API.Name,
		"description": apiDetail.API.Description,
		"base_url":    apiDetail.API.BaseUrl,
		"methods":     []map[string]interface{}{},
	}

	for _, method := range apiDetail.Methods {
		methodMap := map[string]interface{}{
			"id":          method.Method.ID,
			"http_method": method.Method.HttpMethod,
			"endpoint":    method.Method.Endpoint,
			"call_price":  method.Method.CallPrice.Int.String(),
			"is_free":     method.Method.CallPrice.Int.String() == "0",
		}

		if apiDetail.Wallet != nil {
			methodMap["payment_info"] = map[string]interface{}{
				"recipient_wallet": apiDetail.Wallet.WalletAddress,
				"network":          apiDetail.Wallet.Network,
			}
		}

		result["methods"] = append(result["methods"].([]map[string]interface{}), methodMap)
	}

	return result
}
