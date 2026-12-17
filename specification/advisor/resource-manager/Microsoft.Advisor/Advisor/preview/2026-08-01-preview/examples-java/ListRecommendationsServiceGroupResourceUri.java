
/**
 * Samples for Recommendations ListByTenant.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListRecommendationsServiceGroupResourceUri.json
     */
    /**
     * Sample code: ListRecommendationsServiceGroupResourceUri.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void
        listRecommendationsServiceGroupResourceUri(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().listByTenant("providers/microsoft.management/serviceGroups/serviceGroupXYZ", null, 10,
            null, com.azure.core.util.Context.NONE);
    }
}
