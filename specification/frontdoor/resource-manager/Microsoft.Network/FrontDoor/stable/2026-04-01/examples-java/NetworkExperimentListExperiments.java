
/**
 * Samples for Experiments ListByProfile.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/NetworkExperimentListExperiments.json
     */
    /**
     * Sample code: Gets a list of Experiments.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void getsAListOfExperiments(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.experiments().listByProfile("MyResourceGroup", "MyProfile", com.azure.core.util.Context.NONE);
    }
}
