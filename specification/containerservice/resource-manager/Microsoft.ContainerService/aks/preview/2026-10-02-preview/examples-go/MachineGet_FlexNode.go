package armcontainerservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v10"
)

// Generated from example definition: 2026-10-02-preview/MachineGet_FlexNode.json
func ExampleMachinesClient_Get_getAFlexNodeMachine() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcontainerservice.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewMachinesClient().Get(ctx, "rg1", "clustername1", "flexnode1", "flexnode-machine1", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armcontainerservice.MachinesClientGetResponse{
	// 	Machine: armcontainerservice.Machine{
	// 		Name: to.Ptr("flexnode-machine1"),
	// 		Type: to.Ptr("Microsoft.ContainerService/managedClusters/agentPools/machines"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ContainerService/managedClusters/clustername1/agentPools/flexnode1/machines/flexnode-machine1"),
	// 		Properties: &armcontainerservice.MachineProperties{
	// 			ETag: to.Ptr("beb6dc6a-a542-4e3e-9e33-aa3d0ae5da43"),
	// 			ProvisioningState: to.Ptr("Succeeded"),
	// 			Kubernetes: &armcontainerservice.MachineKubernetesProfile{
	// 				NodeName: to.Ptr("flexnode-machine1"),
	// 				OrchestratorVersion: to.Ptr("1.32"),
	// 				CurrentOrchestratorVersion: to.Ptr("1.32.7"),
	// 				MaxPods: to.Ptr[int32](110),
	// 				NodeLabels: map[string]*string{
	// 					"node-role": to.Ptr("edge"),
	// 				},
	// 			},
	// 			FlexNodesProfile: &armcontainerservice.MachineFlexNodesProfile{
	// 				DisconnectTolerance: &armcontainerservice.DisconnectToleranceProfile{
	// 					Enabled: to.Ptr(true),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
