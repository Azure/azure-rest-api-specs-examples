
/**
 * Samples for ResiliencyReviews Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ResiliencyReviewsGet.json
     */
    /**
     * Sample code: GetResiliencyReview.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getResiliencyReview(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.resiliencyReviews().getWithResponse("11111111-1111-2222-3333-444444444444",
            com.azure.core.util.Context.NONE);
    }
}
