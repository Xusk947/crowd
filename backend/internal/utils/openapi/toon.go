package openapi

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/alpkeskin/gotoon"
)

type EndpointInfo struct {
	Method      string          `json:"method"`
	Path        string          `json:"path"`
	Summary     string          `json:"summary"`
	Description string          `json:"description"`
	Tags        []string        `json:"tags"`
	Parameters  []ParameterInfo `json:"parameters,omitempty"`
	Responses   []ResponseInfo  `json:"responses,omitempty"`
}

type ParameterInfo struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
	Schema      string `json:"schema,omitempty"`
}

type ResponseInfo struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Schema      string `json:"schema,omitempty"`
}

type ModelInfo struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Description string         `json:"description,omitempty"`
	Properties  []PropertyInfo `json:"properties,omitempty"`
	EnumValues  []string       `json:"enum_values,omitempty"`
}

type PropertyInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	Example     string `json:"example,omitempty"`
	Enum        string `json:"enum,omitempty"`
}

type APIDocumentation struct {
	Title       string         `json:"title"`
	Version     string         `json:"version"`
	Description string         `json:"description"`
	BasePath    string         `json:"base_path"`
	Endpoints   []EndpointInfo `json:"endpoints"`
	Models      []ModelInfo    `json:"models"`
}

func ConvertOpenAPIToTOON(swaggerPath string) (string, error) {
	data, err := os.ReadFile(swaggerPath)
	if err != nil {
		return "", fmt.Errorf("failed to read swagger file: %w", err)
	}

	var spec OpenAPISpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return "", fmt.Errorf("failed to parse swagger JSON: %w", err)
	}

	doc := APIDocumentation{
		Title:       spec.Info.Title,
		Version:     spec.Info.Version,
		Description: spec.Info.Description,
		BasePath:    spec.BasePath,
		Endpoints:   []EndpointInfo{},
		Models:      []ModelInfo{},
	}

	pathKeys := make([]string, 0, len(spec.Paths))
	for path := range spec.Paths {
		pathKeys = append(pathKeys, path)
	}
	sort.Strings(pathKeys)

	for _, path := range pathKeys {
		methods := spec.Paths[path]

		methodKeys := make([]string, 0, len(methods))
		for method := range methods {
			methodKeys = append(methodKeys, method)
		}
		sort.Strings(methodKeys)

		for _, method := range methodKeys {
			endpoint := methods[method]

			endpointInfo := EndpointInfo{
				Method:      method,
				Path:        path,
				Summary:     endpoint.Summary,
				Description: endpoint.Description,
				Tags:        endpoint.Tags,
				Parameters:  []ParameterInfo{},
				Responses:   []ResponseInfo{},
			}

			for _, param := range endpoint.Parameters {
				paramInfo := ParameterInfo{
					Name:        param.Name,
					In:          param.In,
					Type:        param.Type,
					Required:    param.Required,
					Description: param.Description,
				}
				if param.Schema != nil && param.Schema.Ref != "" {
					paramInfo.Schema = extractRefName(param.Schema.Ref)
				}
				endpointInfo.Parameters = append(endpointInfo.Parameters, paramInfo)
			}

			statusCodes := make([]string, 0, len(endpoint.Responses))
			for code := range endpoint.Responses {
				statusCodes = append(statusCodes, code)
			}
			sort.Strings(statusCodes)

			for _, code := range statusCodes {
				resp := endpoint.Responses[code]
				respInfo := ResponseInfo{
					Code:        code,
					Description: resp.Description,
				}
				if resp.Schema != nil {
					respInfo.Schema = extractSchemaName(resp.Schema)
				}
				endpointInfo.Responses = append(endpointInfo.Responses, respInfo)
			}

			doc.Endpoints = append(doc.Endpoints, endpointInfo)
		}
	}

	defKeys := make([]string, 0, len(spec.Definitions))
	for name := range spec.Definitions {
		defKeys = append(defKeys, name)
	}
	sort.Strings(defKeys)

	for _, name := range defKeys {
		def := spec.Definitions[name]

		modelInfo := ModelInfo{
			Name:       name,
			Type:       def.Type,
			Properties: []PropertyInfo{},
		}

		if len(def.Enum) > 0 {
			modelInfo.EnumValues = def.Enum
		}

		if len(def.Properties) > 0 {
			propKeys := make([]string, 0, len(def.Properties))
			for propName := range def.Properties {
				propKeys = append(propKeys, propName)
			}
			sort.Strings(propKeys)

			for _, propName := range propKeys {
				prop := def.Properties[propName]
				propType := prop.Type
				if propType == "" && prop.Ref != "" {
					propType = extractRefName(prop.Ref)
				}
				if propType == "" && len(prop.AllOf) > 0 {
					for _, allOfItem := range prop.AllOf {
						if allOfItem.Ref != "" {
							propType = extractRefName(allOfItem.Ref)
							break
						}
					}
				}

				propInfo := PropertyInfo{
					Name:        propName,
					Type:        propType,
					Description: prop.Description,
				}

				if prop.Example != nil {
					propInfo.Example = fmt.Sprintf("%v", prop.Example)
				}

				if len(prop.Enum) > 0 {
					propInfo.Enum = fmt.Sprintf("[%v]", prop.Enum)
				}

				modelInfo.Properties = append(modelInfo.Properties, propInfo)
			}
		}

		doc.Models = append(doc.Models, modelInfo)
	}

	toonStr, err := gotoon.Encode(doc,
		gotoon.WithIndent(2),
		gotoon.WithLengthMarker(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to encode to TOON: %w", err)
	}

	return toonStr, nil
}

func extractRefName(ref string) string {
	if ref == "" {
		return ""
	}
	parts := []rune(ref)
	lastSlash := -1
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == '/' {
			lastSlash = i
			break
		}
	}
	if lastSlash >= 0 && lastSlash < len(parts)-1 {
		return string(parts[lastSlash+1:])
	}
	return ref
}

func extractSchemaName(schema *RefSchema) string {
	if schema.Ref != "" {
		return extractRefName(schema.Ref)
	}

	if len(schema.AllOf) > 0 {
		var refs []string
		for _, item := range schema.AllOf {
			if item.Ref != "" {
				refs = append(refs, extractRefName(item.Ref))
			}
		}
		if len(refs) > 0 {
			result := ""
			for i, ref := range refs {
				if i > 0 {
					result += "+"
				}
				result += ref
			}
			return result
		}
	}

	return ""
}
