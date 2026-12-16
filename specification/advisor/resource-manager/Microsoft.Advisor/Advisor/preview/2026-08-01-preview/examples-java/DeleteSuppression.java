
/**
 * Samples for Suppressions Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/DeleteSuppression.json
     */
    /**
     * Sample code: DeleteSuppression.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void deleteSuppression(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.suppressions().deleteWithResponse("resourceUri", "recommendationId", "HardcodedSuppressionName",
            com.azure.core.util.Context.NONE);
    }
}
