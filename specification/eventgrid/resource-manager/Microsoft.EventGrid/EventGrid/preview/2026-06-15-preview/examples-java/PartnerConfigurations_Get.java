
/**
 * Samples for PartnerConfigurations GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerConfigurations_Get.json
     */
    /**
     * Sample code: PartnerConfigurations_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerConfigurationsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerConfigurations().getByResourceGroupWithResponse("examplerg", com.azure.core.util.Context.NONE);
    }
}
