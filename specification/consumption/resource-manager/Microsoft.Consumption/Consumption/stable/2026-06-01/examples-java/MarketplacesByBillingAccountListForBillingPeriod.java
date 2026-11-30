
/**
 * Samples for Marketplaces List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MarketplacesByBillingAccountListForBillingPeriod.json
     */
    /**
     * Sample code: BillingAccountMarketplacesListForBillingPeriod.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void billingAccountMarketplacesListForBillingPeriod(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.marketplaces().list("providers/Microsoft.Billing/billingAccounts/123456", null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
