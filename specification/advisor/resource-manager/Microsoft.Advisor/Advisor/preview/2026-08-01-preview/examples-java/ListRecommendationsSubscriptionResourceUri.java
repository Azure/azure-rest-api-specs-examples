
import com.azure.resourcemanager.advisor.models.RecommendationListMode;

/**
 * Samples for Recommendations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListRecommendationsSubscriptionResourceUri.json
     */
    /**
     * Sample code: ListRecommendationsSubscriptionResourceUri.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void
        listRecommendationsSubscriptionResourceUri(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().list(null, RecommendationListMode.ALL, 10, null, com.azure.core.util.Context.NONE);
    }
}
