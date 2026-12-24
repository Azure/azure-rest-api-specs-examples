
/**
 * Samples for PartnerDestinations GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerDestinations_Get.json
     */
    /**
     * Sample code: PartnerDestinations_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerDestinationsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerDestinations().getByResourceGroupWithResponse("examplerg", "examplePartnerDestinationName1",
            com.azure.core.util.Context.NONE);
    }
}
