
/**
 * Samples for PartnerNamespaces GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerNamespaces_Get.json
     */
    /**
     * Sample code: PartnerNamespaces_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerNamespacesGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerNamespaces().getByResourceGroupWithResponse("examplerg", "examplePartnerNamespaceName1",
            com.azure.core.util.Context.NONE);
    }
}
