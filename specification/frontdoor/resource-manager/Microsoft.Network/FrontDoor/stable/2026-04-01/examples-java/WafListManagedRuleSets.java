
/**
 * Samples for ManagedRuleSets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/WafListManagedRuleSets.json
     */
    /**
     * Sample code: List Policies ManagedRuleSets in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void
        listPoliciesManagedRuleSetsInAResourceGroup(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.managedRuleSets().list(com.azure.core.util.Context.NONE);
    }
}
