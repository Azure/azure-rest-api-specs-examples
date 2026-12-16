
import com.azure.resourcemanager.azurestackhci.models.AppliedCapacityPolicy;
import com.azure.resourcemanager.azurestackhci.models.CapacitySettingProperties;
import java.util.Arrays;

/**
 * Samples for CapacitySettings CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/CreateOrUpdateCapacitySettings.json
     */
    /**
     * Sample code: Create or update Capacity Settings.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        createOrUpdateCapacitySettings(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.capacitySettings().define("default").withExistingCluster("test-rg", "myCluster")
            .withProperties(new CapacitySettingProperties().withAppliedPolicy(
                new AppliedCapacityPolicy().withCpuOvercommitRatio(1.5D).withSystemReservationRatio(0.1D)
                    .withFailureDomainReservationCount(1).withReservedNodes(Arrays.asList("machine-2"))))
            .create();
    }
}
