
/**
 * Samples for ResiliencyReviews List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ResiliencyReviewsList.json
     */
    /**
     * Sample code: ListResiliencyReviews.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void listResiliencyReviews(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.resiliencyReviews().list(null, null, null, com.azure.core.util.Context.NONE);
    }
}
