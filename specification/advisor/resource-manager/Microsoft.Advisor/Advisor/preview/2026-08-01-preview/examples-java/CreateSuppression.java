
/**
 * Samples for Suppressions Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/CreateSuppression.json
     */
    /**
     * Sample code: CreateSuppression.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void createSuppression(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.suppressions().define("2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b45")
            .withExistingRecommendation("resourceUri",
                "2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b36")
            .withTtl("07:00:00:00").create();
    }
}
