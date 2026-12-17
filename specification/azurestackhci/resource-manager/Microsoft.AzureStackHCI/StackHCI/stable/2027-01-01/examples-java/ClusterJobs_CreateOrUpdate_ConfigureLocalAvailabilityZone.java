
import com.azure.resourcemanager.azurestackhci.models.DeploymentMode;
import com.azure.resourcemanager.azurestackhci.models.HciConfigureLocalAvailabilityZoneJobProperties;
import com.azure.resourcemanager.azurestackhci.models.LocalAvailabilityZoneConfiguration;
import com.azure.resourcemanager.azurestackhci.models.LocalAvailabilityZoneEntry;
import java.util.Arrays;

/**
 * Samples for ClusterJobs CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/ClusterJobs_CreateOrUpdate_ConfigureLocalAvailabilityZone.json
     */
    /**
     * Sample code: ClusterJobs_CreateOrUpdate_ConfigureLocalAvailabilityZone.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void clusterJobsCreateOrUpdateConfigureLocalAvailabilityZone(
        com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.clusterJobs().define("ConfigureLocalAvailabilityZone").withExistingCluster("test-rg", "myCluster")
            .withProperties(new HciConfigureLocalAvailabilityZoneJobProperties()
                .withDeploymentMode(DeploymentMode.DEPLOY)
                .withLocalAvailabilityZoneConfiguration(new LocalAvailabilityZoneConfiguration().withPrefix("Rack")
                    .withZones(Arrays.asList(
                        new LocalAvailabilityZoneEntry().withNodes(Arrays.asList("ASRR1N42R13U17", "ASRR1N42R13U18")),
                        new LocalAvailabilityZoneEntry().withNodes(Arrays.asList("ASRR1N42R13U19", "ASRR1N42R13U20")),
                        new LocalAvailabilityZoneEntry().withNodes(Arrays.asList("ASRR1N42R13U21", "ASRR1N42R13U22")),
                        new LocalAvailabilityZoneEntry()
                            .withNodes(Arrays.asList("ASRR1N42R13U23", "ASRR1N42R13U24"))))))
            .create();
    }
}
