
/**
 * Samples for PartnerTopics GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerTopics_Get.json
     */
    /**
     * Sample code: PartnerTopics_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerTopicsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerTopics().getByResourceGroupWithResponse("examplerg", "examplePartnerTopicName1",
            com.azure.core.util.Context.NONE);
    }
}
