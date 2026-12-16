
/**
 * Samples for Assessments List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListAssessments.json
     */
    /**
     * Sample code: ListAssessments.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void listAssessments(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.assessments().list(null, null, com.azure.core.util.Context.NONE);
    }
}
