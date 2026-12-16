
/**
 * Samples for Recommendations GetByServiceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetRecommendationDetailByServiceGroup.json
     */
    /**
     * Sample code: GetRecommendationDetailByServiceGroup.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getRecommendationDetailByServiceGroup(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().getByServiceGroupWithResponse("serviceGroupXYZ",
            "37c93209-4bfb-4f3b-8874-ccc718f7a467", com.azure.core.util.Context.NONE);
    }
}
