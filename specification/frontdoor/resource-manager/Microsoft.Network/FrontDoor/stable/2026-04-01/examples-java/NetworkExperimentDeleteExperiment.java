
/**
 * Samples for Experiments Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/NetworkExperimentDeleteExperiment.json
     */
    /**
     * Sample code: Deletes an Experiment.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void deletesAnExperiment(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.experiments().delete("MyResourceGroup", "MyProfile", "MyExperiment", com.azure.core.util.Context.NONE);
    }
}
