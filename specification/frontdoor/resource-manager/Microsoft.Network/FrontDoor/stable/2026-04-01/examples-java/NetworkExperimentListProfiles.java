
/**
 * Samples for NetworkExperimentProfiles List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/NetworkExperimentListProfiles.json
     */
    /**
     * Sample code: List NetworkExperiment Profiles in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void
        listNetworkExperimentProfilesInAResourceGroup(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.networkExperimentProfiles().list(com.azure.core.util.Context.NONE);
    }
}
