
import com.azure.resourcemanager.costmanagement.models.ExternalCloudProviderType;

/**
 * Samples for Alerts ListExternal.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExternalBillingAccountAlerts.json
     */
    /**
     * Sample code: ExternalBillingAccountAlerts.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        externalBillingAccountAlerts(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.alerts().listExternalWithResponse(ExternalCloudProviderType.EXTERNAL_BILLING_ACCOUNTS, "100",
            com.azure.core.util.Context.NONE);
    }
}
