
/**
 * Samples for Organizations GetElasticToAzureSubscriptionMapping.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/Organizations_GetElasticToAzureSubscriptionMapping.json
     */
    /**
     * Sample code: Organizations_GetElasticToAzureSubscriptionMapping.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void
        organizationsGetElasticToAzureSubscriptionMapping(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.organizations().getElasticToAzureSubscriptionMappingWithResponse(com.azure.core.util.Context.NONE);
    }
}
