
import com.azure.resourcemanager.quota.models.QuotaTransferProperties;

/**
 * Samples for QuotaTransfers CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_CreateOrUpdate.json
     */
    /**
     * Sample code: QuotaTransfers_CreateOrUpdate - donor submit.
     * 
     * @param manager Entry point to QuotaManager.
     */
    public static void quotaTransfersCreateOrUpdateDonorSubmit(com.azure.resourcemanager.quota.QuotaManager manager) {
        manager.quotaTransfers().define("compute-stdDv5-uplift-101").withExistingLocation("Microsoft.Compute", "eastus")
            .withProperties(new QuotaTransferProperties().withDisplayName("Move 50 Dv5 vCPU to recipient")
                .withComment("Backfill for new prod fleet rollout.")
                .withDestinationSubscriptionId("aaaaaaaa-bbbb-cccc-dddd-000000000002")
                .withResourceName("standardDv5Family").withAmount(50L).withAutoApprove(false))
            .create();
    }
}
