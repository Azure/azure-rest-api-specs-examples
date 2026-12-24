
/**
 * Samples for GenerateDetailedCostReportOperationResults Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/GenerateDetailedCostReportOperationResultsBySubscriptionScope.json
     */
    /**
     * Sample code: Get details of the operation result.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        getDetailsOfTheOperationResult(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateDetailedCostReportOperationResults().get("00000000-0000-0000-0000-000000000000",
            "subscriptions/00000000-0000-0000-0000-000000000000", com.azure.core.util.Context.NONE);
    }
}
