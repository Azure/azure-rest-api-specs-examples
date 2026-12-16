
/**
 * Samples for Recommendations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetRecommendationDetailSubscriptionResourceUri.json
     */
    /**
     * Sample code: GetRecommendationDetailSubscriptionResourceUri.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void
        getRecommendationDetailSubscriptionResourceUri(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().getWithResponse(
            "subscriptions/a5481ee1-95df-47d0-85d4-dd3f0dfa19bc/resourceGroups/resourceGroup/providers/Microsoft.Compute/availabilitysets/armavset",
            "2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b45", com.azure.core.util.Context.NONE);
    }
}
