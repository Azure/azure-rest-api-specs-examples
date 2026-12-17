
/**
 * Samples for RecommendationMetadata Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/GetRecommendationMetadataEntity.json
     */
    /**
     * Sample code: GetMetadata.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void getMetadata(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendationMetadatas().getWithResponse("types", com.azure.core.util.Context.NONE);
    }
}
