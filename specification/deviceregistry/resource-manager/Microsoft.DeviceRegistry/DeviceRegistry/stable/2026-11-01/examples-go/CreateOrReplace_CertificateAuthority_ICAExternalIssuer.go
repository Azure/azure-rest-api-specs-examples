package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/CreateOrReplace_CertificateAuthority_ICAExternalIssuer.json
func ExampleCertificateAuthoritiesClient_BeginCreateOrReplace_createOrReplaceAnExternalIntermediateCertificateAuthority() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewCertificateAuthoritiesClient().BeginCreateOrReplace(ctx, "rgdeviceregistry", "mynamespace", "myexternalica", armdeviceregistry.CertificateAuthority{
		Properties: &armdeviceregistry.IntermediateCertificateAuthorityProperties{
			CertificateAuthorityType: to.Ptr(armdeviceregistry.CertificateAuthorityTypeICA),
			KeyType:                  to.Ptr(armdeviceregistry.CertificateAuthorityKeyTypeECC),
			Issuer: &armdeviceregistry.ExternalCertificateAuthorityIssuer{
				IssuerType: to.Ptr(armdeviceregistry.CertificateAuthorityIssuerTypeExternal),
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
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rgdeviceregistry/providers/Microsoft.DeviceRegistry/namespaces/mynamespace/certificateAuthorities/myexternalica"),
	// 		Name: to.Ptr("myexternalica"),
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
	// 			Issuer: &armdeviceregistry.ExternalCertificateAuthorityIssuer{
	// 				IssuerType: to.Ptr(armdeviceregistry.CertificateAuthorityIssuerTypeExternal),
	// 				CertificateSigningRequest: to.Ptr("-----BEGIN CERTIFICATE REQUEST-----\\nMIID...\\n-----END CERTIFICATE REQUEST-----"),
	// 				Thumbprint: to.Ptr("A1B2C3D4E5F6"),
	// 				Status: to.Ptr(armdeviceregistry.CertificateAuthorityStatusPendingActivation),
	// 			},
	// 			Subject: to.Ptr("CN=myexternalica"),
	// 		},
	// 	},
	// }
}
