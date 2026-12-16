
import com.azure.resourcemanager.enclave.models.CheckAddressSpaceAvailabilityRequest;

/**
 * Samples for Community CheckAddressSpaceAvailability.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01-preview/Community_PostCheckAddressSpaceAvailability.json
     */
    /**
     * Sample code: Community_CheckAddressSpaceAvailability.
     * 
     * @param manager Entry point to AzureEnclaveManager.
     */
    public static void
        communityCheckAddressSpaceAvailability(com.azure.resourcemanager.enclave.AzureEnclaveManager manager) {
        manager.communities().checkAddressSpaceAvailabilityWithResponse("rgopenapi", "TestMyCommunity",
            new CheckAddressSpaceAvailabilityRequest().withCommunityResourceId(
                "/subscriptions/c64f6eca-bdc5-4bc2-88d6-f8f1dc23f86c/resourceGroups/TestMyRg/providers/Microsoft.Mission/communities/TestMyCommunity")
                .withPrefixLength(23),
            com.azure.core.util.Context.NONE);
    }
}
