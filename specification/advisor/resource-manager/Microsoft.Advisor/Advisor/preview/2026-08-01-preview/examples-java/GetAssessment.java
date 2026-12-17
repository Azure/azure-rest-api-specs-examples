
/**
 * Samples for Assessments Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetAssessment.json
     */
    /**
     * Sample code: GetAssessment.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getAssessment(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.assessments().getWithResponse("assessment1", com.azure.core.util.Context.NONE);
    }
}
