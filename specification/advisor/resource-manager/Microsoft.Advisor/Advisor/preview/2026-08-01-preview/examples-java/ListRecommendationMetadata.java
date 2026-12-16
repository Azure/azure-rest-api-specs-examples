
/**
 * Samples for RecommendationMetadata List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListRecommendationMetadata.json
     */
    /**
     * Sample code: GetMetadata.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getMetadata(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendationMetadatas().list(null, com.azure.core.util.Context.NONE);
    }
}
