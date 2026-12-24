
import com.azure.resourcemanager.costmanagement.models.ExternalCloudProviderType;

/**
 * Samples for Alerts ListExternal.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExternalSubscriptionAlerts.json
     */
    /**
     * Sample code: ExternalSubscriptionAlerts.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        externalSubscriptionAlerts(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.alerts().listExternalWithResponse(ExternalCloudProviderType.EXTERNAL_SUBSCRIPTIONS, "100",
            com.azure.core.util.Context.NONE);
    }
}
