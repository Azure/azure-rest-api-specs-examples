
/**
 * Samples for MarkupRules Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MarkupRulesDelete.json
     */
    /**
     * Sample code: MarkupRulesDelete.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void markupRulesDelete(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.markupRules().deleteWithResponse(
            "2af90bea-080c-438c-8977-17cddd5f115a:ef5ce3cf-f5af-4fcb-a5ed-c376e1d6d2b6",
            "cbf78278-f4b8-43d9-8f13-47112da1c63e", "markup-2022", com.azure.core.util.Context.NONE);
    }
}
