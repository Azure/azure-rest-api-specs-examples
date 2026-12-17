
/**
 * Samples for CommunityEndpoints Sync.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01-preview/CommunityEndpoints_Sync.json
     */
    /**
     * Sample code: CommunityEndpoints_Sync.
     * 
     * @param manager Entry point to AzureEnclaveManager.
     */
    public static void communityEndpointsSync(com.azure.resourcemanager.enclave.AzureEnclaveManager manager) {
        manager.communityEndpoints().sync("rgopenapi", "TestMyCommunity", "TestMyCommunityEndpoint",
            com.azure.core.util.Context.NONE);
    }
}
