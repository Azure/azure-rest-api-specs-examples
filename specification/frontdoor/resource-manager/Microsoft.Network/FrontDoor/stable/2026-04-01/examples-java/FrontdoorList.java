
/**
 * Samples for FrontDoors ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/FrontdoorList.json
     */
    /**
     * Sample code: List Front Doors in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void listFrontDoorsInAResourceGroup(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.frontDoors().listByResourceGroup("rg1", com.azure.core.util.Context.NONE);
    }
}
