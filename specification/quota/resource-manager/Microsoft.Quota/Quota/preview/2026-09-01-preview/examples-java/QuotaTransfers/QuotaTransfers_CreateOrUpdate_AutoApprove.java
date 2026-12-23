
import com.azure.resourcemanager.quota.models.QuotaTransferProperties;

/**
 * Samples for QuotaTransfers CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_CreateOrUpdate_AutoApprove.json
     */
    /**
     * Sample code: QuotaTransfers_CreateOrUpdate - autoApprove same-tenant.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void
        quotaTransfersCreateOrUpdateAutoApproveSameTenant(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().define("compute-stdDv5-autoapprove-202")
            .withExistingLocation("Microsoft.Compute", "eastus")
            .withProperties(new QuotaTransferProperties().withDisplayName("Move 25 Dv5 vCPU - auto approved")
                .withDestinationSubscriptionId("aaaaaaaa-bbbb-cccc-dddd-000000000002")
                .withResourceName("standardDv5Family").withAmount(25L).withAutoApprove(true))
            .create();
    }
}
