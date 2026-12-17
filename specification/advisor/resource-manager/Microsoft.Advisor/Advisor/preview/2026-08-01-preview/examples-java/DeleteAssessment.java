
/**
 * Samples for Assessments Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/DeleteAssessment.json
     */
    /**
     * Sample code: DeleteAssessment.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void deleteAssessment(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.assessments().deleteWithResponse("assessment1", com.azure.core.util.Context.NONE);
    }
}
