
/**
 * Samples for FrontDoors Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/FrontdoorDelete.json
     */
    /**
     * Sample code: Delete Front Door.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void deleteFrontDoor(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.frontDoors().delete("rg1", "frontDoor1", com.azure.core.util.Context.NONE);
    }
}
