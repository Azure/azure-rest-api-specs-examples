
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/DepartmentDimensionsList.json
     */
    /**
     * Sample code: DepartmentDimensionsList-Legacy.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        departmentDimensionsListLegacy(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Billing/billingAccounts/100/departments/123", null, null, null,
            null, com.azure.core.util.Context.NONE);
    }
}
