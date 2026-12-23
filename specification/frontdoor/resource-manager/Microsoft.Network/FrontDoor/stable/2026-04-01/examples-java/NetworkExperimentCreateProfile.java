
import com.azure.resourcemanager.frontdoor.models.State;

/**
 * Samples for NetworkExperimentProfiles CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/NetworkExperimentCreateProfile.json
     */
    /**
     * Sample code: Creates an NetworkExperiment Profile in a Resource Group.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void createsAnNetworkExperimentProfileInAResourceGroup(
        com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.networkExperimentProfiles().define("MyProfile").withExistingResourceGroup("MyResourceGroup")
            .withRegion("WestUs").withEnabledState(State.ENABLED).create();
    }
}
