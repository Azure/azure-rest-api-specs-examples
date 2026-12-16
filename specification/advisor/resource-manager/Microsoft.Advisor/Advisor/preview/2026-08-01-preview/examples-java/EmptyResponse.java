
/**
 * Samples for Recommendations GetGenerateStatus.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/EmptyResponse.json
     */
    /**
     * Sample code: GetGenerateStatus.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getGenerateStatus(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().getGenerateStatusWithResponse("123e4567-e89b-12d3-a456-426614174000",
            com.azure.core.util.Context.NONE);
    }
}
