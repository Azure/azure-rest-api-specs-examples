
/**
 * Samples for ComponentCurrentBillingFeatures Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2015-05-01/CurrentBillingFeaturesGet.json
     */
    /**
     * Sample code: ComponentCurrentBillingFeaturesGet.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void componentCurrentBillingFeaturesGet(
        com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.componentCurrentBillingFeatures().getWithResponse("my-resource-group", "my-component",
            com.azure.core.util.Context.NONE);
    }
}
