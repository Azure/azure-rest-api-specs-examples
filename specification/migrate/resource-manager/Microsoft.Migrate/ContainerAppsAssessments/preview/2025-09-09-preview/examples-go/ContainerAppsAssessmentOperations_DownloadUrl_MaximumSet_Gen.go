package armmigratecontainerappsassessments_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/migrate/armmigratecontainerappsassessments"
)

// Generated from example definition: 2025-09-09-preview/ContainerAppsAssessmentOperations_DownloadUrl_MaximumSet_Gen.json
func ExampleContainerAppsAssessmentOperationsClient_BeginDownloadURL() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmigratecontainerappsassessments.NewClientFactory("572C3D3F-425D-4AE8-A935-72631EADDE56", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewContainerAppsAssessmentOperationsClient().BeginDownloadURL(ctx, "rgcontainerAppsAssessments", "testProject", "testcontainerAppsAssessment", nil)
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
	// res = armmigratecontainerappsassessments.ContainerAppsAssessmentOperationsClientDownloadURLResponse{
	// 	DownloadURL: armmigratecontainerappsassessments.DownloadURL{
	// 		AssessmentReportURL: to.Ptr("this-will-be-a-valid-blob-sas-uri"),
	// 		ExpirationTime: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 10, 707000000, time.UTC)),
	// 	},
	// }
}
