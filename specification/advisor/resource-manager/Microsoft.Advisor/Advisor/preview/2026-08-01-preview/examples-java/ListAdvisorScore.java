
/**
 * Samples for AdvisorScores List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListAdvisorScore.json
     */
    /**
     * Sample code: ListAdvisorScore.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void listAdvisorScore(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.advisorScores().list(com.azure.core.util.Context.NONE);
    }
}
