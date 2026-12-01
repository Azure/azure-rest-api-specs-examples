
/**
 * Samples for UsageDetails List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/UsageDetailsListByMCABillingProfile.json
     */
    /**
     * Sample code: BillingProfileUsageDetailsList-Modern.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        billingProfileUsageDetailsListModern(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.usageDetails().list("providers/Microsoft.Billing/BillingAccounts/1234:56789/billingProfiles/2468", null,
            null, null, null, null, com.azure.core.util.Context.NONE);
    }
}
