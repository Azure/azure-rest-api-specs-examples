package armfrontdoor_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/frontdoor/armfrontdoor/v2"
)

// Generated from example definition: 2026-04-01/WafPolicyCreateOrUpdate.json
func ExamplePoliciesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armfrontdoor.NewClientFactory("subid", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewPoliciesClient().BeginCreateOrUpdate(ctx, "rg1", "Policy1", armfrontdoor.WebApplicationFirewallPolicy{
		Location: to.Ptr("WestUs"),
		Properties: &armfrontdoor.WebApplicationFirewallPolicyProperties{
			PolicySettings: &armfrontdoor.PolicySettings{
				EnabledState:                           to.Ptr(armfrontdoor.PolicyEnabledStateEnabled),
				Mode:                                   to.Ptr(armfrontdoor.PolicyModePrevention),
				RedirectURL:                            to.Ptr("http://www.bing.com"),
				CustomBlockResponseStatusCode:          to.Ptr[int32](429),
				CustomBlockResponseBody:                to.Ptr("PGh0bWw+CjxoZWFkZXI+PHRpdGxlPkhlbGxvPC90aXRsZT48L2hlYWRlcj4KPGJvZHk+CkhlbGxvIHdvcmxkCjwvYm9keT4KPC9odG1sPg=="),
				RequestBodyCheck:                       to.Ptr(armfrontdoor.PolicyRequestBodyCheckDisabled),
				JavascriptChallengeExpirationInMinutes: to.Ptr[int32](30),
				CaptchaExpirationInMinutes:             to.Ptr[int32](30),
				LogScrubbing: &armfrontdoor.PolicySettingsLogScrubbing{
					State: to.Ptr(armfrontdoor.WebApplicationFirewallScrubbingStateEnabled),
					ScrubbingRules: []*armfrontdoor.WebApplicationFirewallScrubbingRules{
						{
							MatchVariable:         to.Ptr(armfrontdoor.ScrubbingRuleEntryMatchVariableRequestIPAddress),
							SelectorMatchOperator: to.Ptr(armfrontdoor.ScrubbingRuleEntryMatchOperatorEqualsAny),
							State:                 to.Ptr(armfrontdoor.ScrubbingRuleEntryStateEnabled),
						},
					},
				},
			},
			CustomRules: &armfrontdoor.CustomRuleList{
				Rules: []*armfrontdoor.CustomRule{
					{
						Name:               to.Ptr("Rule1"),
						Priority:           to.Ptr[int32](1),
						RuleType:           to.Ptr(armfrontdoor.RuleTypeRateLimitRule),
						RateLimitThreshold: to.Ptr[int32](1000),
						MatchConditions: []*armfrontdoor.MatchCondition{
							{
								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
								Operator:      to.Ptr(armfrontdoor.OperatorIPMatch),
								MatchValue: []*string{
									to.Ptr("192.168.1.0/24"),
									to.Ptr("10.0.0.0/24"),
								},
							},
						},
						Action: to.Ptr(armfrontdoor.ActionTypeBlock),
					},
					{
						Name:     to.Ptr("Rule2"),
						Priority: to.Ptr[int32](2),
						RuleType: to.Ptr(armfrontdoor.RuleTypeMatchRule),
						MatchConditions: []*armfrontdoor.MatchCondition{
							{
								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
								Operator:      to.Ptr(armfrontdoor.OperatorGeoMatch),
								MatchValue: []*string{
									to.Ptr("CH"),
								},
							},
							{
								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRequestHeader),
								Operator:      to.Ptr(armfrontdoor.OperatorContains),
								Selector:      to.Ptr("UserAgent"),
								MatchValue: []*string{
									to.Ptr("windows"),
								},
								Transforms: []*armfrontdoor.TransformType{
									to.Ptr(armfrontdoor.TransformTypeLowercase),
								},
							},
						},
						Action: to.Ptr(armfrontdoor.ActionTypeBlock),
					},
					{
						Name:               to.Ptr("Rule3"),
						Priority:           to.Ptr[int32](1),
						RuleType:           to.Ptr(armfrontdoor.RuleTypeRateLimitRule),
						RateLimitThreshold: to.Ptr[int32](1000),
						MatchConditions: []*armfrontdoor.MatchCondition{
							{
								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
								Operator:      to.Ptr(armfrontdoor.OperatorServiceTagMatch),
								MatchValue: []*string{
									to.Ptr("AzureBackup"),
									to.Ptr("AzureBotService"),
								},
							},
						},
						Action: to.Ptr(armfrontdoor.ActionTypeCAPTCHA),
					},
				},
			},
			ManagedRules: &armfrontdoor.ManagedRuleSetList{
				ManagedRuleSets: []*armfrontdoor.ManagedRuleSet{
					{
						RuleSetType:    to.Ptr("Microsoft_DefaultRuleSet"),
						RuleSetVersion: to.Ptr("2.2"),
						RuleSetAction:  to.Ptr(armfrontdoor.ManagedRuleSetActionTypeBlock),
						Exclusions: []*armfrontdoor.ManagedRuleExclusion{
							{
								MatchVariable:         to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableRequestHeaderNames),
								SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorEquals),
								Selector:              to.Ptr("User-Agent"),
							},
						},
						RuleGroupOverrides: []*armfrontdoor.ManagedRuleGroupOverride{
							{
								RuleGroupName: to.Ptr("SQLI"),
								Exclusions: []*armfrontdoor.ManagedRuleExclusion{
									{
										MatchVariable:         to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableRequestCookieNames),
										SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorStartsWith),
										Selector:              to.Ptr("token"),
									},
								},
								Rules: []*armfrontdoor.ManagedRuleOverride{
									{
										RuleID:       to.Ptr("942100"),
										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateEnabled),
										Action:       to.Ptr(armfrontdoor.ActionTypeRedirect),
										Exclusions: []*armfrontdoor.ManagedRuleExclusion{
											{
												MatchVariable:         to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableQueryStringArgNames),
												SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorEquals),
												Selector:              to.Ptr("query"),
											},
										},
									},
									{
										RuleID:       to.Ptr("942110"),
										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateDisabled),
									},
								},
							},
						},
					},
					{
						RuleSetType:    to.Ptr("Microsoft_HTTPDDoSRuleSet"),
						RuleSetVersion: to.Ptr("1.0"),
						RuleGroupOverrides: []*armfrontdoor.ManagedRuleGroupOverride{
							{
								RuleGroupName: to.Ptr("ExcessiveRequests"),
								Rules: []*armfrontdoor.ManagedRuleOverride{
									{
										RuleID:       to.Ptr("500100"),
										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateEnabled),
										Action:       to.Ptr(armfrontdoor.ActionTypeBlock),
										Sensitivity:  to.Ptr(armfrontdoor.SensitivityTypeHigh),
									},
								},
							},
						},
					},
				},
				ExceptionsList: &armfrontdoor.ManagedRuleSetExceptionList{
					Exceptions: []*armfrontdoor.ManagedRuleSetException{
						{
							MatchVariable:         to.Ptr(armfrontdoor.ExceptionMatchVariableRequestHeaderNames),
							SelectorMatchOperator: to.Ptr(armfrontdoor.ExceptionSelectorMatchOperatorEquals),
							Selector:              to.Ptr("User-Agent"),
							ValueMatchOperator:    to.Ptr(armfrontdoor.ExceptionValueMatchOperatorContains),
							MatchValues: []*string{
								to.Ptr("Mozilla"),
							},
							Scopes: []*armfrontdoor.ManagedRuleSetScope{
								{
									RuleSetType:    to.Ptr("Microsoft_DefaultRuleSet"),
									RuleSetVersion: to.Ptr("2.2"),
								},
								{
									RuleSetType:    to.Ptr("Microsoft_HTTPDDoSRuleSet"),
									RuleSetVersion: to.Ptr("1.0"),
								},
							},
						},
					},
				},
			},
		},
		SKU: &armfrontdoor.SKU{
			Name: to.Ptr(armfrontdoor.SKUNamePremiumAzureFrontDoor),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	res, err := poller.PollUntilDone(ctx, nil)
	if err != nil {
		log.Fatalf("failed to poll the result: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armfrontdoor.PoliciesClientCreateOrUpdateResponse{
	// 	WebApplicationFirewallPolicy: armfrontdoor.WebApplicationFirewallPolicy{
	// 		Name: to.Ptr("Policy1"),
	// 		ID: to.Ptr("/subscriptions/subid/resourceGroups/rg1/providers/Microsoft.Network/FrontDoorWebApplicationFirewallPolicies/Policy1"),
	// 		Type: to.Ptr("Microsoft.Network/frontdoorwebapplicationfirewallpolicies"),
	// 		Tags: map[string]*string{
	// 			"key1": to.Ptr("value1"),
	// 			"key2": to.Ptr("value2"),
	// 		},
	// 		Location: to.Ptr("WestUs"),
	// 		Properties: &armfrontdoor.WebApplicationFirewallPolicyProperties{
	// 			ResourceState: to.Ptr(armfrontdoor.PolicyResourceStateEnabled),
	// 			ProvisioningState: to.Ptr("Succeeded"),
	// 			PolicySettings: &armfrontdoor.PolicySettings{
	// 				EnabledState: to.Ptr(armfrontdoor.PolicyEnabledStateEnabled),
	// 				Mode: to.Ptr(armfrontdoor.PolicyModePrevention),
	// 				RedirectURL: to.Ptr("http://www.bing.com"),
	// 				CustomBlockResponseStatusCode: to.Ptr[int32](429),
	// 				CustomBlockResponseBody: to.Ptr("PGh0bWw+CjxoZWFkZXI+PHRpdGxlPkhlbGxvPC90aXRsZT48L2hlYWRlcj4KPGJvZHk+CkhlbGxvIHdvcmxkCjwvYm9keT4KPC9odG1sPg=="),
	// 				RequestBodyCheck: to.Ptr(armfrontdoor.PolicyRequestBodyCheckDisabled),
	// 				JavascriptChallengeExpirationInMinutes: to.Ptr[int32](30),
	// 				LogScrubbing: &armfrontdoor.PolicySettingsLogScrubbing{
	// 					State: to.Ptr(armfrontdoor.WebApplicationFirewallScrubbingStateEnabled),
	// 					ScrubbingRules: []*armfrontdoor.WebApplicationFirewallScrubbingRules{
	// 						{
	// 							MatchVariable: to.Ptr(armfrontdoor.ScrubbingRuleEntryMatchVariableRequestIPAddress),
	// 							SelectorMatchOperator: to.Ptr(armfrontdoor.ScrubbingRuleEntryMatchOperatorEqualsAny),
	// 							State: to.Ptr(armfrontdoor.ScrubbingRuleEntryStateEnabled),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			CustomRules: &armfrontdoor.CustomRuleList{
	// 				Rules: []*armfrontdoor.CustomRule{
	// 					{
	// 						Name: to.Ptr("Rule1"),
	// 						Priority: to.Ptr[int32](1),
	// 						EnabledState: to.Ptr(armfrontdoor.CustomRuleEnabledStateEnabled),
	// 						RuleType: to.Ptr(armfrontdoor.RuleTypeRateLimitRule),
	// 						RateLimitDurationInMinutes: to.Ptr[int32](0),
	// 						RateLimitThreshold: to.Ptr[int32](1000),
	// 						MatchConditions: []*armfrontdoor.MatchCondition{
	// 							{
	// 								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
	// 								Operator: to.Ptr(armfrontdoor.OperatorIPMatch),
	// 								NegateCondition: to.Ptr(false),
	// 								MatchValue: []*string{
	// 									to.Ptr("192.168.1.0/24"),
	// 									to.Ptr("10.0.0.0/24"),
	// 								},
	// 								Transforms: []*armfrontdoor.TransformType{
	// 								},
	// 							},
	// 						},
	// 						Action: to.Ptr(armfrontdoor.ActionTypeBlock),
	// 					},
	// 					{
	// 						Name: to.Ptr("Rule2"),
	// 						Priority: to.Ptr[int32](2),
	// 						EnabledState: to.Ptr(armfrontdoor.CustomRuleEnabledStateEnabled),
	// 						RuleType: to.Ptr(armfrontdoor.RuleTypeMatchRule),
	// 						RateLimitDurationInMinutes: to.Ptr[int32](0),
	// 						RateLimitThreshold: to.Ptr[int32](0),
	// 						MatchConditions: []*armfrontdoor.MatchCondition{
	// 							{
	// 								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
	// 								Operator: to.Ptr(armfrontdoor.OperatorGeoMatch),
	// 								NegateCondition: to.Ptr(false),
	// 								MatchValue: []*string{
	// 									to.Ptr("CH"),
	// 								},
	// 							},
	// 							{
	// 								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRequestHeader),
	// 								Selector: to.Ptr("UserAgent"),
	// 								Operator: to.Ptr(armfrontdoor.OperatorContains),
	// 								NegateCondition: to.Ptr(false),
	// 								MatchValue: []*string{
	// 									to.Ptr("windows"),
	// 								},
	// 								Transforms: []*armfrontdoor.TransformType{
	// 									to.Ptr(armfrontdoor.TransformTypeLowercase),
	// 								},
	// 							},
	// 						},
	// 						Action: to.Ptr(armfrontdoor.ActionTypeBlock),
	// 					},
	// 					{
	// 						Name: to.Ptr("rule3"),
	// 						Priority: to.Ptr[int32](1),
	// 						RuleType: to.Ptr(armfrontdoor.RuleTypeRateLimitRule),
	// 						RateLimitThreshold: to.Ptr[int32](1000),
	// 						MatchConditions: []*armfrontdoor.MatchCondition{
	// 							{
	// 								MatchVariable: to.Ptr(armfrontdoor.MatchVariableRemoteAddr),
	// 								Operator: to.Ptr(armfrontdoor.OperatorServiceTagMatch),
	// 								NegateCondition: to.Ptr(false),
	// 								MatchValue: []*string{
	// 									to.Ptr("AzureBackup"),
	// 									to.Ptr("AzureBotService"),
	// 								},
	// 								Transforms: []*armfrontdoor.TransformType{
	// 								},
	// 							},
	// 						},
	// 						Action: to.Ptr(armfrontdoor.ActionTypeCAPTCHA),
	// 					},
	// 				},
	// 			},
	// 			ManagedRules: &armfrontdoor.ManagedRuleSetList{
	// 				ManagedRuleSets: []*armfrontdoor.ManagedRuleSet{
	// 					{
	// 						RuleSetType: to.Ptr("DefaultRuleSet"),
	// 						RuleSetVersion: to.Ptr("1.0"),
	// 						RuleSetAction: to.Ptr(armfrontdoor.ManagedRuleSetActionTypeBlock),
	// 						Exclusions: []*armfrontdoor.ManagedRuleExclusion{
	// 							{
	// 								MatchVariable: to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableRequestHeaderNames),
	// 								SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorEquals),
	// 								Selector: to.Ptr("User-Agent"),
	// 							},
	// 						},
	// 						RuleGroupOverrides: []*armfrontdoor.ManagedRuleGroupOverride{
	// 							{
	// 								RuleGroupName: to.Ptr("SQLI"),
	// 								Exclusions: []*armfrontdoor.ManagedRuleExclusion{
	// 									{
	// 										MatchVariable: to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableRequestCookieNames),
	// 										SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorStartsWith),
	// 										Selector: to.Ptr("token"),
	// 									},
	// 								},
	// 								Rules: []*armfrontdoor.ManagedRuleOverride{
	// 									{
	// 										RuleID: to.Ptr("942100"),
	// 										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateEnabled),
	// 										Action: to.Ptr(armfrontdoor.ActionTypeRedirect),
	// 										Exclusions: []*armfrontdoor.ManagedRuleExclusion{
	// 											{
	// 												MatchVariable: to.Ptr(armfrontdoor.ManagedRuleExclusionMatchVariableQueryStringArgNames),
	// 												SelectorMatchOperator: to.Ptr(armfrontdoor.ManagedRuleExclusionSelectorMatchOperatorEquals),
	// 												Selector: to.Ptr("query"),
	// 											},
	// 										},
	// 									},
	// 									{
	// 										RuleID: to.Ptr("942110"),
	// 										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateDisabled),
	// 									},
	// 								},
	// 							},
	// 						},
	// 					},
	// 					{
	// 						RuleSetType: to.Ptr("Microsoft_HTTPDDoSRuleSet"),
	// 						RuleSetVersion: to.Ptr("1.0"),
	// 						RuleGroupOverrides: []*armfrontdoor.ManagedRuleGroupOverride{
	// 							{
	// 								RuleGroupName: to.Ptr("ExcessiveRequests"),
	// 								Rules: []*armfrontdoor.ManagedRuleOverride{
	// 									{
	// 										RuleID: to.Ptr("500100"),
	// 										EnabledState: to.Ptr(armfrontdoor.ManagedRuleEnabledStateEnabled),
	// 										Action: to.Ptr(armfrontdoor.ActionTypeBlock),
	// 										Sensitivity: to.Ptr(armfrontdoor.SensitivityTypeHigh),
	// 									},
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 			FrontendEndpointLinks: []*armfrontdoor.FrontendEndpointLink{
	// 			},
	// 			SecurityPolicyLinks: []*armfrontdoor.SecurityPolicyLink{
	// 			},
	// 		},
	// 		SKU: &armfrontdoor.SKU{
	// 			Name: to.Ptr(armfrontdoor.SKUNamePremiumAzureFrontDoor),
	// 		},
	// 	},
	// }
}
