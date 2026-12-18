package armaigateway_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/aigateway/armaigateway"
)

// Generated from example definition: 2026-11-01/AiGatewayToolServerCreateOpenApi.json
func ExampleToolServerResourcesClient_CreateOrUpdate_createAnOpenApiToolServerWithInlineAndUrlDocumentSources() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armaigateway.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewToolServerResourcesClient().CreateOrUpdate(ctx, "example-rg", "example-gateway", "default", "openapi-tools", armaigateway.ToolServerResource{
		Properties: &armaigateway.ToolServerProperties{
			Endpoints: []*armaigateway.ToolServerEndpoint{
				{
					ID:        to.Ptr("inline-endpoint"),
					Namespace: to.Ptr("weather"),
					Kind:      to.Ptr(armaigateway.ToolServerEndpointSourceKindOpenAPI),
					OpenAPI: &armaigateway.OpenAPIConfiguration{
						SpecSource: &armaigateway.OpenAPISpecSource{
							Type:          to.Ptr(armaigateway.ToolServerOpenAPISourceTypeInline),
							ContentBase64: []byte("eyJvcGVuYXBpIjoiMy4wLjMiLCJpbmZvIjp7InRpdGxlIjoiRXhhbXBsZSB3ZWF0aGVyIHRvb2xzIiwidmVyc2lvbiI6IjEuMC4wIn0sInNlcnZlcnMiOlt7InVybCI6Imh0dHBzOi8vYXBpLmNvbnRvc28uY29tIn1dLCJwYXRocyI6eyIvd2VhdGhlciI6eyJnZXQiOnsib3BlcmF0aW9uSWQiOiJnZXRXZWF0aGVyIiwicmVzcG9uc2VzIjp7IjIwMCI6eyJkZXNjcmlwdGlvbiI6IlN1Y2Nlc3MifX19fX19"),
						},
					},
					Authentication: &armaigateway.ToolServerAuthentication{
						Headers: []*armaigateway.SecretHeader{
							{
								Name:  to.Ptr("x-api-key"),
								Value: to.Ptr("{api-key}"),
							},
						},
					},
					Mode: to.Ptr(armaigateway.FailureModeFailClosed),
				},
				{
					ID:        to.Ptr("url-endpoint"),
					Namespace: to.Ptr("forecast"),
					Kind:      to.Ptr(armaigateway.ToolServerEndpointSourceKindOpenAPI),
					OpenAPI: &armaigateway.OpenAPIConfiguration{
						SpecSource: &armaigateway.OpenAPISpecSource{
							Type: to.Ptr(armaigateway.ToolServerOpenAPISourceTypeURL),
							URL:  to.Ptr("https://api.contoso.com/openapi.json"),
						},
					},
					Mode: to.Ptr(armaigateway.FailureModeFailOpen),
				},
			},
			DisplayName:    to.Ptr("OpenAPI tools"),
			ToolServerType: to.Ptr(armaigateway.ToolServerTypeOpenAPI),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armaigateway.ToolServerResourcesClientCreateOrUpdateResponse{
	// 	ToolServerResource: armaigateway.ToolServerResource{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.ApiManagement/aigateways/example-gateway/workspaces/default/toolServers/openapi-tools"),
	// 		Name: to.Ptr("openapi-tools"),
	// 		Type: to.Ptr("Microsoft.ApiManagement/aigateways/workspaces/toolServers"),
	// 		Properties: &armaigateway.ToolServerProperties{
	// 			ProvisioningState: to.Ptr(armaigateway.ProvisioningStateSucceeded),
	// 			Endpoints: []*armaigateway.ToolServerEndpoint{
	// 				{
	// 					ID: to.Ptr("inline-endpoint"),
	// 					Namespace: to.Ptr("weather"),
	// 					Kind: to.Ptr(armaigateway.ToolServerEndpointSourceKindOpenAPI),
	// 					OpenAPI: &armaigateway.OpenAPIConfiguration{
	// 						SpecSource: &armaigateway.OpenAPISpecSource{
	// 							Type: to.Ptr(armaigateway.ToolServerOpenAPISourceTypeInline),
	// 						},
	// 					},
	// 					Authentication: &armaigateway.ToolServerAuthentication{
	// 						Headers: []*armaigateway.SecretHeader{
	// 							{
	// 								Name: to.Ptr("x-api-key"),
	// 							},
	// 						},
	// 					},
	// 					Mode: to.Ptr(armaigateway.FailureModeFailClosed),
	// 				},
	// 				{
	// 					ID: to.Ptr("url-endpoint"),
	// 					Namespace: to.Ptr("forecast"),
	// 					Kind: to.Ptr(armaigateway.ToolServerEndpointSourceKindOpenAPI),
	// 					OpenAPI: &armaigateway.OpenAPIConfiguration{
	// 						SpecSource: &armaigateway.OpenAPISpecSource{
	// 							Type: to.Ptr(armaigateway.ToolServerOpenAPISourceTypeURL),
	// 							URL: to.Ptr("https://api.contoso.com/openapi.json"),
	// 						},
	// 					},
	// 					Mode: to.Ptr(armaigateway.FailureModeFailOpen),
	// 				},
	// 			},
	// 			DisplayName: to.Ptr("OpenAPI tools"),
	// 			ToolServerType: to.Ptr(armaigateway.ToolServerTypeOpenAPI),
	// 		},
	// 	},
	// }
}
