
/**
 * Samples for EventsOperation ListByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/EventsGetByBillingAccount-Contributor.json
     */
    /**
     * Sample code: EventsGetByBillingAccount-Contributor.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        eventsGetByBillingAccountContributor(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.eventsOperations().listByBillingAccount("1234:5678", null, com.azure.core.util.Context.NONE);
    }
}
