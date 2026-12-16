
/**
 * Samples for Recommendations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetRecommendationDetailServiceGroupResourceUri.json
     */
    /**
     * Sample code: GetRecommendationDetailServiceGroupResourceUri.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void
        getRecommendationDetailServiceGroupResourceUri(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().getWithResponse("providers/microsoft.management/serviceGroup/serviceGroupXYZ",
            "37c93209-4bfb-4f3b-8874-ccc718f7a467", com.azure.core.util.Context.NONE);
    }
}
