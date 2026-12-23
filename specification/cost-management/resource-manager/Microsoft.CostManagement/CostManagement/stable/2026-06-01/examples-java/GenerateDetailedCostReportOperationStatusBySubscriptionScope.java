
/**
 * Samples for GenerateDetailedCostReportOperationStatus Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/GenerateDetailedCostReportOperationStatusBySubscriptionScope.json
     */
    /**
     * Sample code: Get details of the operation status.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        getDetailsOfTheOperationStatus(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateDetailedCostReportOperationStatus().getWithResponse("00000000-0000-0000-0000-000000000000",
            "subscriptions/00000000-0000-0000-0000-000000000000", com.azure.core.util.Context.NONE);
    }
}
