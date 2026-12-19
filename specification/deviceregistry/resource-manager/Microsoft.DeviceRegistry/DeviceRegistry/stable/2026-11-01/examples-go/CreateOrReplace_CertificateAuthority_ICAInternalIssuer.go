package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/CreateOrReplace_CertificateAuthority_ICAInternalIssuer.json
func ExampleCertificateAuthoritiesClient_BeginCreateOrReplace_createOrReplaceAnInternalIntermediateCertificateAuthority() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewCertificateAuthoritiesClient().BeginCreateOrReplace(ctx, "rgdeviceregistry", "mynamespace", "myica", armdeviceregistry.CertificateAuthority{
		Properties: &armdeviceregistry.IntermediateCertificateAuthorityProperties{
			CertificateAuthorityType: to.Ptr(armdeviceregistry.CertificateAuthorityTypeICA),
			KeyType:                  to.Ptr(armdeviceregistry.CertificateAuthorityKeyTypeECC),
			Issuer: &armdeviceregistry.MicrosoftCertificateAuthorityIssuer{
				IssuerType:                     to.Ptr(armdeviceregistry.CertificateAuthorityIssuerTypeMicrosoft),
				CertificateAuthorityResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rgdeviceregistry/providers/Microsoft.DeviceRegistry/namespaces/mynamespace/certificateAuthorities/myrootca"),
			},
		},
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
		},
		Location: to.Ptr("East US 2"),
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
	// res = armdeviceregistry.CertificateAuthoritiesClientCreateOrReplaceResponse{
	// 	CertificateAuthority: armdeviceregistry.CertificateAuthority{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rgdeviceregistry/providers/Microsoft.DeviceRegistry/namespaces/mynamespace/certificateAuthorities/myica"),
	// 		Name: to.Ptr("myica"),
	// 		Type: to.Ptr("Microsoft.DeviceRegistry/namespaces/certificateAuthorities"),
	// 		Location: to.Ptr("East US 2"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("production"),
	// 		},
	// 		Properties: &armdeviceregistry.IntermediateCertificateAuthorityProperties{
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
	// 			UUID: to.Ptr("00000000-0000-0000-0000-000000000000"),
	// 			CertificateAuthorityType: to.Ptr(armdeviceregistry.CertificateAuthorityTypeICA),
	// 			KeyType: to.Ptr(armdeviceregistry.CertificateAuthorityKeyTypeECC),
	// 			Issuer: &armdeviceregistry.MicrosoftCertificateAuthorityIssuer{
	// 				IssuerType: to.Ptr(armdeviceregistry.CertificateAuthorityIssuerTypeMicrosoft),
	// 				CertificateAuthorityResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rgdeviceregistry/providers/Microsoft.DeviceRegistry/namespaces/mynamespace/certificateAuthorities/myrootca"),
	// 			},
	// 			Subject: to.Ptr("CN=myica"),
	// 			ValidityNotBefore: to.Ptr(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)),
	// 			ValidityNotAfter: to.Ptr(time.Date(2031, time.January, 1, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 	},
	// }
}
