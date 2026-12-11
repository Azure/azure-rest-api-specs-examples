
/**
 * Samples for ChildResources List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/ChildResources_List.json
     */
    /**
     * Sample code: GetCurrentChildHealthByResource.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        getCurrentChildHealthByResource(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.childResources().list(
            "subscriptions/227b734f-e14f-4de6-b7fc-3190c21e69f6/resourceGroups/JUHACKETRHCTEST/providers/Microsoft.Compute/virtualMachineScaleSets/rhctest",
            null, null, com.azure.core.util.Context.NONE);
    }
}
