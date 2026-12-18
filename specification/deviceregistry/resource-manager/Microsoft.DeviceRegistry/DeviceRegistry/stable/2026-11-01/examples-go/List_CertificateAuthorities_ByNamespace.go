package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/List_CertificateAuthorities_ByNamespace.json
func ExampleCertificateAuthoritiesClient_NewListByNamespacePager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewCertificateAuthoritiesClient().NewListByNamespacePager("rgdeviceregistry", "mynamespace", nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("failed to advance page: %v", err)
		}
		for _, v := range page.Value {
			// You could use page here. We use blank identifier for just demo purposes.
			_ = v
		}
		// If the HTTP response code is 200 as defined in example definition, your page structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
		// page = armdeviceregistry.CertificateAuthoritiesClientListByNamespaceResponse{
		// 	CertificateAuthorityListResult: armdeviceregistry.CertificateAuthorityListResult{
		// 		Value: []*armdeviceregistry.CertificateAuthority{
		// 			{
		// 				Properties: &armdeviceregistry.RootCertificateAuthorityProperties{
		// 					ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
		// 					UUID: to.Ptr("00000000-0000-0000-0000-000000000000"),
		// 					CertificateAuthorityType: to.Ptr(armdeviceregistry.CertificateAuthorityTypeRoot),
		// 					KeyType: to.Ptr(armdeviceregistry.CertificateAuthorityKeyTypeECC),
		// 					Subject: to.Ptr("CN=myrootca"),
		// 					ValidityNotBefore: to.Ptr(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 					ValidityNotAfter: to.Ptr(time.Date(2031, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 				},
		// 				Tags: map[string]*string{
		// 					"environment": to.Ptr("production"),
		// 				},
		// 				Location: to.Ptr("East US 2"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rgdeviceregistry/providers/Microsoft.DeviceRegistry/namespaces/mynamespace/certificateAuthorities/myrootca"),
		// 				Name: to.Ptr("myrootca"),
		// 				Type: to.Ptr("Microsoft.DeviceRegistry/namespaces/certificateAuthorities"),
		// 			},
		// 		},
		// 	},
		// }
	}
}
