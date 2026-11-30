
/**
 * Samples for Marketplaces List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MarketplacesByDepartmentList.json
     */
    /**
     * Sample code: DepartmentMarketplacesList.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void departmentMarketplacesList(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.marketplaces().list("providers/Microsoft.Billing/departments/123456", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
