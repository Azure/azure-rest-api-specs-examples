
/**
 * Samples for Marketplaces List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MarketplacesByDepartment_ListByBillingPeriod.json
     */
    /**
     * Sample code: DepartmentMarketplacesListForBillingPeriod.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        departmentMarketplacesListForBillingPeriod(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.marketplaces().list("providers/Microsoft.Billing/departments/123456", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
