
import com.azure.resourcemanager.purestorageblock.models.LinkSaaSRequest;

/**
 * Samples for Reservations LinkSaaS.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_LinkSaaS_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_LinkSaaS.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        reservationsLinkSaaS(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().linkSaaS("rgpurestorage", "reservation-01", new LinkSaaSRequest().withSaaSResourceId(
            "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/rgpurestorage/providers/Microsoft.SaaS/resources/saas-resource-01"),
            com.azure.core.util.Context.NONE);
    }
}
