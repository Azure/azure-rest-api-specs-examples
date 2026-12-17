
/**
 * Samples for AdvisorScores Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetAdvisorScoreDetail.json
     */
    /**
     * Sample code: GetAdvisorScoreDetail.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getAdvisorScoreDetail(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.advisorScores().getWithResponse("Cost", com.azure.core.util.Context.NONE);
    }
}
