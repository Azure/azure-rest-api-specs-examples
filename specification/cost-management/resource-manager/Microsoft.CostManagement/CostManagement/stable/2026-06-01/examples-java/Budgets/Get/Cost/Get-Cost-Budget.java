
/**
 * Samples for Budgets Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/Get/Cost/Get-Cost-Budget.json
     */
    /**
     * Sample code: Get-Cost-Budget.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void getCostBudget(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().getWithResponse("subscriptions/00000000-0000-0000-0000-000000000000", "TestBudget",
            com.azure.core.util.Context.NONE);
    }
}
