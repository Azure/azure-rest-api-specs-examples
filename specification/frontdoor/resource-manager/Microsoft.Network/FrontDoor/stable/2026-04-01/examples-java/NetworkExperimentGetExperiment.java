
/**
 * Samples for Experiments Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/NetworkExperimentGetExperiment.json
     */
    /**
     * Sample code: Gets an Experiment by ExperimentName.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void getsAnExperimentByExperimentName(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.experiments().getWithResponse("MyResourceGroup", "MyProfile", "MyExperiment",
            com.azure.core.util.Context.NONE);
    }
}
