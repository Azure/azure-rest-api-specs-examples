
import com.azure.resourcemanager.azurestackhci.models.AppliedCapacityPolicy;
import com.azure.resourcemanager.azurestackhci.models.CapacitySetting;
import com.azure.resourcemanager.azurestackhci.models.CapacitySettingPatchProperties;
import java.util.Arrays;

/**
 * Samples for CapacitySettings Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/UpdateCapacitySettings.json
     */
    /**
     * Sample code: Update Capacity Settings policy (Day N edit).
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        updateCapacitySettingsPolicyDayNEdit(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        CapacitySetting resource = manager.capacitySettings()
            .getWithResponse("test-rg", "myCluster", "default", com.azure.core.util.Context.NONE).getValue();
        resource.update()
            .withProperties(new CapacitySettingPatchProperties().withAppliedPolicy(
                new AppliedCapacityPolicy().withCpuOvercommitRatio(1.5D).withSystemReservationRatio(0.1D)
                    .withFailureDomainReservationCount(1).withReservedNodes(Arrays.asList("machine-2"))))
            .apply();
    }
}
