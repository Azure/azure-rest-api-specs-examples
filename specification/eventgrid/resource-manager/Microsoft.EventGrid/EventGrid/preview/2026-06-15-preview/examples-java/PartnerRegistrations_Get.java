
/**
 * Samples for PartnerRegistrations GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerRegistrations_Get.json
     */
    /**
     * Sample code: PartnerRegistrations_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerRegistrationsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerRegistrations().getByResourceGroupWithResponse("examplerg", "examplePartnerRegistrationName1",
            com.azure.core.util.Context.NONE);
    }
}
