
/**
 * Samples for AssessmentTypes List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListAssessmentTypes.json
     */
    /**
     * Sample code: GetAssessmentTypes.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getAssessmentTypes(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.assessmentTypes().list(com.azure.core.util.Context.NONE);
    }
}
