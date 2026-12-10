
/**
 * Samples for EventOperation FetchBilllingCommunicationDetailsBySubscriptionIdAndTrackingId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Event_fetchBillingCommunicationDetailsBySubscriptionIdAndTrackingId.json
     */
    /**
     * Sample code: BillingEventDetailsBySubscriptionIdAndTrackingId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void billingEventDetailsBySubscriptionIdAndTrackingId(
        com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.eventOperations().fetchBilllingCommunicationDetailsBySubscriptionIdAndTrackingIdWithResponse(
            "eventTrackingId", com.azure.core.util.Context.NONE);
    }
}
