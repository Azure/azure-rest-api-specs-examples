package armcostmanagementpriceestimation_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagementpriceestimation"
)

// Generated from example definition: 2026-10-01-preview/EstimatePricesPartialPrice.json
func ExamplePriceEstimationClient_BeginEstimatePrices_reportAComponentWhosePriceIsUnavailableWithoutTreatingItAsZero() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcostmanagementpriceestimation.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewPriceEstimationClient().BeginEstimatePrices(ctx, armcostmanagementpriceestimation.EstimateContent{
		Resources: []*armcostmanagementpriceestimation.EstimateResourceInput{
			{
				ResourceType:       to.Ptr("Microsoft.Compute/virtualMachines"),
				ResourceAPIVersion: to.Ptr("2024-07-01"),
				Inputs: []*armcostmanagementpriceestimation.EstimateNamedValue{
					{
						Name: to.Ptr("resource"),
						Value: &armcostmanagementpriceestimation.EstimateObjectValue{
							Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
							Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
								{
									Name: to.Ptr("location"),
									Value: &armcostmanagementpriceestimation.EstimateStringValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
										Value: to.Ptr("eastus"),
									},
								},
								{
									Name: to.Ptr("properties"),
									Value: &armcostmanagementpriceestimation.EstimateObjectValue{
										Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
										Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
											{
												Name: to.Ptr("hardwareProfile"),
												Value: &armcostmanagementpriceestimation.EstimateObjectValue{
													Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
													Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
														{
															Name: to.Ptr("vmSize"),
															Value: &armcostmanagementpriceestimation.EstimateStringValue{
																Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
																Value: to.Ptr("Standard_D2s_v5"),
															},
														},
													},
												},
											},
											{
												Name: to.Ptr("storageProfile"),
												Value: &armcostmanagementpriceestimation.EstimateObjectValue{
													Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
													Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
														{
															Name: to.Ptr("osDisk"),
															Value: &armcostmanagementpriceestimation.EstimateObjectValue{
																Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
																Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
																	{
																		Name: to.Ptr("osType"),
																		Value: &armcostmanagementpriceestimation.EstimateStringValue{
																			Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
																			Value: to.Ptr("Linux"),
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
					{
						Name: to.Ptr("usage"),
						Value: &armcostmanagementpriceestimation.EstimateObjectValue{
							Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
							Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
								{
									Name: to.Ptr("purchaseOption"),
									Value: &armcostmanagementpriceestimation.EstimateStringValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
										Value: to.Ptr("PayAsYouGo"),
									},
								},
								{
									Name: to.Ptr("instanceCount"),
									Value: &armcostmanagementpriceestimation.EstimateNumberValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindNumber),
										Value: to.Ptr[float64](1),
									},
								},
								{
									Name: to.Ptr("hoursPerMonth"),
									Value: &armcostmanagementpriceestimation.EstimateNumberValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindNumber),
										Value: to.Ptr[float64](730),
									},
								},
								{
									Name: to.Ptr("bandwidth"),
									Value: &armcostmanagementpriceestimation.EstimateArrayValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindArray),
										Items: []armcostmanagementpriceestimation.EstimateValueClassification{},
									},
								},
							},
						},
					},
				},
			},
			{
				ResourceType:       to.Ptr("Microsoft.Compute/disks"),
				ResourceAPIVersion: to.Ptr("2024-03-02"),
				Inputs: []*armcostmanagementpriceestimation.EstimateNamedValue{
					{
						Name: to.Ptr("resource"),
						Value: &armcostmanagementpriceestimation.EstimateObjectValue{
							Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
							Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
								{
									Name: to.Ptr("location"),
									Value: &armcostmanagementpriceestimation.EstimateStringValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
										Value: to.Ptr("eastus"),
									},
								},
								{
									Name: to.Ptr("sku"),
									Value: &armcostmanagementpriceestimation.EstimateObjectValue{
										Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
										Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
											{
												Name: to.Ptr("name"),
												Value: &armcostmanagementpriceestimation.EstimateStringValue{
													Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
													Value: to.Ptr("Premium_LRS"),
												},
											},
										},
									},
								},
								{
									Name: to.Ptr("properties"),
									Value: &armcostmanagementpriceestimation.EstimateObjectValue{
										Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
										Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
											{
												Name: to.Ptr("diskSizeGB"),
												Value: &armcostmanagementpriceestimation.EstimateNumberValue{
													Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindNumber),
													Value: to.Ptr[float64](128),
												},
											},
										},
									},
								},
							},
						},
					},
					{
						Name: to.Ptr("usage"),
						Value: &armcostmanagementpriceestimation.EstimateObjectValue{
							Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindObject),
							Members: []*armcostmanagementpriceestimation.EstimateNamedValue{
								{
									Name: to.Ptr("count"),
									Value: &armcostmanagementpriceestimation.EstimateNumberValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindNumber),
										Value: to.Ptr[float64](1),
									},
								},
								{
									Name: to.Ptr("purchaseOption"),
									Value: &armcostmanagementpriceestimation.EstimateStringValue{
										Kind:  to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
										Value: to.Ptr("PayAsYouGo"),
									},
								},
							},
						},
					},
				},
			},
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
	// res = armcostmanagementpriceestimation.PriceEstimationClientEstimatePricesResponse{
	// 	EstimateResult: armcostmanagementpriceestimation.EstimateResult{
	// 		Currency: to.Ptr("USD"),
	// 		PricingAsOf: to.Ptr(time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC)),
	// 		Coverage: to.Ptr("SubmittedPricingInputs"),
	// 		Results: []*armcostmanagementpriceestimation.EstimateResourceResult{
	// 			{
	// 				InputIndex: to.Ptr[int32](0),
	// 				Configuration: &armcostmanagementpriceestimation.EstimateEffectiveConfiguration{
	// 					ResourceType: to.Ptr("Microsoft.Compute/virtualMachines"),
	// 					ResourceAPIVersion: to.Ptr("2024-07-01"),
	// 					DefaultedFields: []*string{
	// 						to.Ptr("/resource/properties/licenseType"),
	// 						to.Ptr("/usage/software/family"),
	// 						to.Ptr("/usage/software/purchaseOption"),
	// 					},
	// 					AssumedUsageFields: []*string{
	// 					},
	// 					AppliedValues: []*armcostmanagementpriceestimation.EstimateAppliedValue{
	// 						{
	// 							Field: to.Ptr("/resource/properties/licenseType"),
	// 							Value: &armcostmanagementpriceestimation.EstimateStringValue{
	// 								Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
	// 								Value: to.Ptr("None"),
	// 							},
	// 						},
	// 						{
	// 							Field: to.Ptr("/usage/software/family"),
	// 							Value: &armcostmanagementpriceestimation.EstimateStringValue{
	// 								Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
	// 								Value: to.Ptr("OSOnly"),
	// 							},
	// 						},
	// 						{
	// 							Field: to.Ptr("/usage/software/purchaseOption"),
	// 							Value: &armcostmanagementpriceestimation.EstimateStringValue{
	// 								Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindString),
	// 								Value: to.Ptr("LicenseIncluded"),
	// 							},
	// 						},
	// 					},
	// 				},
	// 				Monthly: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 					Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 					Amount: to.Ptr[float64](70.08),
	// 				},
	// 				Upfront: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 					Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 					Amount: to.Ptr[float64](0),
	// 				},
	// 				Components: []*armcostmanagementpriceestimation.EstimateComponentResult{
	// 					{
	// 						Component: to.Ptr("compute"),
	// 						MeterIDs: []*string{
	// 							to.Ptr("a1b2c3d4-0000-4000-8000-000000000001"),
	// 						},
	// 						Monthly: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 							Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 							Amount: to.Ptr[float64](70.08),
	// 						},
	// 						Upfront: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 							Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 							Amount: to.Ptr[float64](0),
	// 						},
	// 					},
	// 				},
	// 				Issues: []*armcostmanagementpriceestimation.EstimateDiagnostic{
	// 				},
	// 				Assumptions: []*armcostmanagementpriceestimation.EstimateDiagnostic{
	// 				},
	// 			},
	// 			{
	// 				InputIndex: to.Ptr[int32](1),
	// 				Configuration: &armcostmanagementpriceestimation.EstimateEffectiveConfiguration{
	// 					ResourceType: to.Ptr("Microsoft.Compute/disks"),
	// 					ResourceAPIVersion: to.Ptr("2024-03-02"),
	// 					DefaultedFields: []*string{
	// 					},
	// 					AssumedUsageFields: []*string{
	// 						to.Ptr("/usage/hoursPerMonth"),
	// 					},
	// 					AppliedValues: []*armcostmanagementpriceestimation.EstimateAppliedValue{
	// 						{
	// 							Field: to.Ptr("/usage/hoursPerMonth"),
	// 							Value: &armcostmanagementpriceestimation.EstimateNumberValue{
	// 								Kind: to.Ptr(armcostmanagementpriceestimation.EstimateValueKindNumber),
	// 								Value: to.Ptr[float64](730),
	// 							},
	// 						},
	// 					},
	// 				},
	// 				Monthly: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 					Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusUnavailable),
	// 				},
	// 				Upfront: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 					Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 					Amount: to.Ptr[float64](0),
	// 				},
	// 				Components: []*armcostmanagementpriceestimation.EstimateComponentResult{
	// 					{
	// 						Component: to.Ptr("capacity"),
	// 						Monthly: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 							Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusUnavailable),
	// 						},
	// 						Upfront: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 							Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 							Amount: to.Ptr[float64](0),
	// 						},
	// 					},
	// 				},
	// 				Issues: []*armcostmanagementpriceestimation.EstimateDiagnostic{
	// 					{
	// 						Code: to.Ptr("RateUnavailable"),
	// 						Message: to.Ptr("No price applicable to the subscription is available for this component; it is not treated as zero."),
	// 						Target: to.Ptr("/resources/1/inputs"),
	// 						Component: to.Ptr("capacity"),
	// 					},
	// 				},
	// 				Assumptions: []*armcostmanagementpriceestimation.EstimateDiagnostic{
	// 				},
	// 			},
	// 		},
	// 		Totals: &armcostmanagementpriceestimation.EstimateTotals{
	// 			Monthly: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 				Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusPartial),
	// 				KnownAmount: to.Ptr[float64](70.08),
	// 			},
	// 			Upfront: &armcostmanagementpriceestimation.EstimateCostSummary{
	// 				Status: to.Ptr(armcostmanagementpriceestimation.EstimateCostStatusComplete),
	// 				Amount: to.Ptr[float64](0),
	// 			},
	// 		},
	// 		Assumptions: []*armcostmanagementpriceestimation.EstimateDiagnostic{
	// 		},
	// 	},
	// }
}
