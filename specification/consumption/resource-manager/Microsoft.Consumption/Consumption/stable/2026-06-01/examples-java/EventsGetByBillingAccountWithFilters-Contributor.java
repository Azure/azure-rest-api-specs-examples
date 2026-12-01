
/**
 * Samples for EventsOperation ListByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/EventsGetByBillingAccountWithFilters-Contributor.json
     */
    /**
     * Sample code: EventsGetByBillingAccountWithFilters-Contributor.json.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void eventsGetByBillingAccountWithFiltersContributorJson(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.eventsOperations().listByBillingAccount("1234:5678",
            "lotid eq 'G202001083926600XXXXX' AND lotsource eq 'consumptioncommitment'",
            com.azure.core.util.Context.NONE);
    }
}
