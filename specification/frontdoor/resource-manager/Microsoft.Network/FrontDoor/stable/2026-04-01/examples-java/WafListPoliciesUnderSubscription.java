
/**
 * Samples for Policies List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/WafListPoliciesUnderSubscription.json
     */
    /**
     * Sample code: Get all Policies in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void getAllPoliciesInAResourceGroup(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.policies().list(com.azure.core.util.Context.NONE);
    }
}
