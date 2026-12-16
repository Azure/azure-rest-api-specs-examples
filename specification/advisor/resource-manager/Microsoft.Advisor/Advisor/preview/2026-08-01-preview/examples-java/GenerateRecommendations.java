
/**
 * Samples for Recommendations Generate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GenerateRecommendations.json
     */
    /**
     * Sample code: GenerateRecommendations.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void generateRecommendations(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().generateWithResponse(com.azure.core.util.Context.NONE);
    }
}
