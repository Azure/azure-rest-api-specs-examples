
/**
 * Samples for MarkupRules List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MarkupRulesList.json
     */
    /**
     * Sample code: MarkupRulesList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void markupRulesList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.markupRules().list("2af90bea-080c-438c-8977-17cddd5f115a:ef5ce3cf-f5af-4fcb-a5ed-c376e1d6d2b6",
            "cbf78278-f4b8-43d9-8f13-47112da1c63e", com.azure.core.util.Context.NONE);
    }
}
