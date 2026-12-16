
import com.azure.resourcemanager.azurestackhci.models.CreatePartitionGpuJobProperties;
import com.azure.resourcemanager.azurestackhci.models.DeploymentMode;

/**
 * Samples for EdgeMachineGpuJobs CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/EdgeMachineGpuJobs_CreateOrUpdate_CreatePartition.json
     */
    /**
     * Sample code: EdgeMachineGpuJobs_CreateOrUpdate_CreatePartition.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void edgeMachineGpuJobsCreateOrUpdateCreatePartition(
        com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.edgeMachineGpuJobs().define("CreatePartition").withExistingGpus("ArcInstance-rg", "machine1", "default")
            .withProperties(
                new CreatePartitionGpuJobProperties().withDeploymentMode(DeploymentMode.VALIDATE).withPartitionCount(4))
            .create();
    }
}
