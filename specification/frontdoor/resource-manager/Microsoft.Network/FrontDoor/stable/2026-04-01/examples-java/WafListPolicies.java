
/**
 * Samples for Policies ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/WafListPolicies.json
     */
    /**
     * Sample code: Get all Policies in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void getAllPoliciesInAResourceGroup(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.policies().listByResourceGroup("rg1", com.azure.core.util.Context.NONE);
    }
}
