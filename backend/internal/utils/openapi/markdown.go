package openapi

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type OpenAPISpec struct {
	Swagger     string                        `json:"swagger"`
	Info        OpenAPIInfo                   `json:"info"`
	BasePath    string                        `json:"basePath"`
	Paths       map[string]map[string]Path    `json:"paths"`
	Definitions map[string]Definition         `json:"definitions"`
	Security    []map[string][]string         `json:"security,omitempty"`
	SecurityDef map[string]SecurityDefinition `json:"securityDefinitions,omitempty"`
}

type OpenAPIInfo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

type Path struct {
	Summary     string                     `json:"summary"`
	Description string                     `json:"description"`
	Tags        []string                   `json:"tags"`
	Consumes    []string                   `json:"consumes"`
	Produces    []string                   `json:"produces"`
	Parameters  []Parameter                `json:"parameters"`
	Responses   map[string]OpenApiResponse `json:"responses"`
}

type Parameter struct {
	Name        string     `json:"name"`
	In          string     `json:"in"`
	Description string     `json:"description"`
	Required    bool       `json:"required"`
	Type        string     `json:"type,omitempty"`
	Schema      *RefSchema `json:"schema,omitempty"`
	Enum        []string   `json:"enum,omitempty"`
}

type OpenApiResponse struct {
	Description string     `json:"description"`
	Schema      *RefSchema `json:"schema,omitempty"`
}

type RefSchema struct {
	Ref        string              `json:"$ref,omitempty"`
	Type       string              `json:"type,omitempty"`
	AllOf      []RefSchema         `json:"allOf,omitempty"`
	Properties map[string]Property `json:"properties,omitempty"`
}

type Definition struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties,omitempty"`
	Enum       []string            `json:"enum,omitempty"`
}

type Property struct {
	Type        string      `json:"type,omitempty"`
	Description string      `json:"description,omitempty"`
	Example     interface{} `json:"example,omitempty"`
	Ref         string      `json:"$ref,omitempty"`
	Enum        []string    `json:"enum,omitempty"`
	AllOf       []RefSchema `json:"allOf,omitempty"`
}

type SecurityDefinition struct {
	Type string `json:"type"`
	Name string `json:"name"`
	In   string `json:"in"`
}

func ReadSwaggerJSON(swaggerPath string) ([]byte, error) {
	data, err := os.ReadFile(swaggerPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read swagger file: %w", err)
	}
	return data, nil
}

func ConvertOpenAPIToMarkdown(swaggerPath string) (string, error) {
	data, err := ReadSwaggerJSON(swaggerPath)
	if err != nil {
		return "", err
	}

	var spec OpenAPISpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return "", fmt.Errorf("failed to parse swagger JSON: %w", err)
	}

	var md strings.Builder

	md.WriteString(fmt.Sprintf("# %s\n\n", spec.Info.Title))
	md.WriteString(fmt.Sprintf("**Version:** %s\n\n", spec.Info.Version))
	md.WriteString(fmt.Sprintf("%s\n\n", spec.Info.Description))
	md.WriteString(fmt.Sprintf("**Base Path:** `%s`\n\n", spec.BasePath))

	if len(spec.SecurityDef) > 0 {
		md.WriteString("## Authentication\n\n")
		for name, secDef := range spec.SecurityDef {
			md.WriteString(fmt.Sprintf("- **%s**: %s (in %s, name: `%s`)\n", name, secDef.Type, secDef.In, secDef.Name))
		}
		md.WriteString("\n")
	}

	md.WriteString("## Endpoints\n\n")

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

			md.WriteString(fmt.Sprintf("### %s `%s`\n\n", strings.ToUpper(method), path))

			if len(endpoint.Tags) > 0 {
				md.WriteString(fmt.Sprintf("**Tags:** %s\n\n", strings.Join(endpoint.Tags, ", ")))
			}

			if endpoint.Summary != "" {
				md.WriteString(fmt.Sprintf("**Summary:** %s\n\n", endpoint.Summary))
			}

			if endpoint.Description != "" {
				md.WriteString(fmt.Sprintf("**Description:** %s\n\n", endpoint.Description))
			}

			if len(endpoint.Parameters) > 0 {
				md.WriteString("**Parameters:**\n\n")
				for _, param := range endpoint.Parameters {
					required := ""
					if param.Required {
						required = " (required)"
					}
					md.WriteString(fmt.Sprintf("- **%s** (%s)%s: %s\n", param.Name, param.In, required, param.Description))

					if param.Schema != nil && param.Schema.Ref != "" {
						refName := strings.TrimPrefix(param.Schema.Ref, "#/definitions/")
						md.WriteString(fmt.Sprintf("  - Schema: `%s`\n", refName))
					}
				}
				md.WriteString("\n")
			}

			if len(endpoint.Responses) > 0 {
				md.WriteString("**Responses:**\n\n")

				statusCodes := make([]string, 0, len(endpoint.Responses))
				for code := range endpoint.Responses {
					statusCodes = append(statusCodes, code)
				}
				sort.Strings(statusCodes)

				for _, code := range statusCodes {
					resp := endpoint.Responses[code]
					md.WriteString(fmt.Sprintf("- **%s**: %s\n", code, resp.Description))

					if resp.Schema != nil {
						schemaInfo := extractSchemaInfo(resp.Schema, &spec)
						if schemaInfo != "" {
							md.WriteString(fmt.Sprintf("  - %s\n", schemaInfo))
						}
					}
				}
				md.WriteString("\n")
			}

			md.WriteString("---\n\n")
		}
	}

	if len(spec.Definitions) > 0 {
		md.WriteString("## Data Models\n\n")

		defKeys := make([]string, 0, len(spec.Definitions))
		for name := range spec.Definitions {
			defKeys = append(defKeys, name)
		}
		sort.Strings(defKeys)

		for _, name := range defKeys {
			def := spec.Definitions[name]
			md.WriteString(fmt.Sprintf("### %s\n\n", name))

			if len(def.Enum) > 0 {
				md.WriteString(fmt.Sprintf("**Type:** %s (enum)\n\n", def.Type))
				md.WriteString("**Values:**\n\n")
				for _, val := range def.Enum {
					md.WriteString(fmt.Sprintf("- `%s`\n", val))
				}
				md.WriteString("\n")
			} else if len(def.Properties) > 0 {
				md.WriteString(fmt.Sprintf("**Type:** %s\n\n", def.Type))
				md.WriteString("**Properties:**\n\n")

				propKeys := make([]string, 0, len(def.Properties))
				for propName := range def.Properties {
					propKeys = append(propKeys, propName)
				}
				sort.Strings(propKeys)

				for _, propName := range propKeys {
					prop := def.Properties[propName]
					propType := prop.Type
					if propType == "" && prop.Ref != "" {
						propType = strings.TrimPrefix(prop.Ref, "#/definitions/")
					}
					if propType == "" && len(prop.AllOf) > 0 {
						for _, allOfItem := range prop.AllOf {
							if allOfItem.Ref != "" {
								propType = strings.TrimPrefix(allOfItem.Ref, "#/definitions/")
								break
							}
						}
					}

					example := ""
					if prop.Example != nil {
						example = fmt.Sprintf(" (example: `%v`)", prop.Example)
					}

					enumInfo := ""
					if len(prop.Enum) > 0 {
						enumInfo = fmt.Sprintf(" [%s]", strings.Join(prop.Enum, ", "))
					}

					md.WriteString(fmt.Sprintf("- **%s**: %s%s%s\n", propName, propType, enumInfo, example))
					if prop.Description != "" {
						md.WriteString(fmt.Sprintf("  - %s\n", prop.Description))
					}
				}
				md.WriteString("\n")
			}
		}
	}

	return md.String(), nil
}

func extractSchemaInfo(schema *RefSchema, spec *OpenAPISpec) string {
	if schema.Ref != "" {
		refName := strings.TrimPrefix(schema.Ref, "#/definitions/")
		return fmt.Sprintf("Schema: `%s`", refName)
	}

	if len(schema.AllOf) > 0 {
		var refs []string
		for _, item := range schema.AllOf {
			if item.Ref != "" {
				refName := strings.TrimPrefix(item.Ref, "#/definitions/")
				refs = append(refs, refName)
			}
		}
		if len(refs) > 0 {
			return fmt.Sprintf("Schema: `%s`", strings.Join(refs, " + "))
		}
	}

	return ""
}
