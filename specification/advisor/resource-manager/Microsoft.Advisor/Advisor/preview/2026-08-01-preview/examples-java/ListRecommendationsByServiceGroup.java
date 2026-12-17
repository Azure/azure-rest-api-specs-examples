
import com.azure.resourcemanager.advisor.models.RecommendationListMode;

/**
 * Samples for Recommendations ListByServiceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/ListRecommendationsByServiceGroup.json
     */
    /**
     * Sample code: ListRecommendationsByServiceGroup.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void listRecommendationsByServiceGroup(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.recommendations().listByServiceGroup("serviceGroupXYZ", null, RecommendationListMode.ALL, 10, null,
            com.azure.core.util.Context.NONE);
    }
}
