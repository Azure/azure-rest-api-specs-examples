
/**
 * Samples for FrontDoors List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/FrontdoorListAll.json
     */
    /**
     * Sample code: List all Front Doors.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void listAllFrontDoors(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.frontDoors().list(com.azure.core.util.Context.NONE);
    }
}
