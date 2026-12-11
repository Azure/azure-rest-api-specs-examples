
/**
 * Samples for SecurityAdvisoryImpactedResources ListBySubscriptionIdAndEventId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/SecurityAdvisoryImpactedResources_ListBySubscriptionId_ListByEventId.json
     */
    /**
     * Sample code: ListSecurityAdvisoryImpactedResourcesBySubscriptionId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void listSecurityAdvisoryImpactedResourcesBySubscriptionId(
        com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.securityAdvisoryImpactedResources().listBySubscriptionIdAndEventId("BC_1-FXZ", null,
            com.azure.core.util.Context.NONE);
    }
}
