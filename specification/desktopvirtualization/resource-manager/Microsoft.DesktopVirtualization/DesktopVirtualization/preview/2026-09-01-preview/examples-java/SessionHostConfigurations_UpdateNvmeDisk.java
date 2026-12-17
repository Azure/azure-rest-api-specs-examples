
import com.azure.resourcemanager.desktopvirtualization.models.DiffDiskOption;
import com.azure.resourcemanager.desktopvirtualization.models.DiffDiskPlacement;
import com.azure.resourcemanager.desktopvirtualization.models.DiffDiskProperties;
import com.azure.resourcemanager.desktopvirtualization.models.DiskInfoProperties;
import com.azure.resourcemanager.desktopvirtualization.models.ManagedDiskProperties;
import com.azure.resourcemanager.desktopvirtualization.models.SessionHostConfigurationPatch;
import com.azure.resourcemanager.desktopvirtualization.models.SessionHostConfigurationPatchProperties;
import com.azure.resourcemanager.desktopvirtualization.models.VirtualMachineDiskType;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for SessionHostConfigurations Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostConfigurations_UpdateNvmeDisk.json
     */
    /**
     * Sample code: SessionHostConfigurations_UpdateNvmeDisk.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostConfigurationsUpdateNvmeDisk(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHostConfigurations().update("resourceGroup1", "hostPool1",
            new SessionHostConfigurationPatch()
                .withProperties(new SessionHostConfigurationPatchProperties().withVmSizeId("Standard_D4ads_v6")
                    .withDiskInfo(new DiskInfoProperties()
                        .withManagedDisk(new ManagedDiskProperties().withType(VirtualMachineDiskType.STANDARD_SSD_LRS))
                        .withDiffDiskSettings(new DiffDiskProperties().withOption(DiffDiskOption.LOCAL)
                            .withPlacement(DiffDiskPlacement.NVME_DISK)))),
            com.azure.core.util.Context.NONE);
    }

    // Use "Map.of" if available
    @SuppressWarnings("unchecked")
    private static <T> Map<String, T> mapOf(Object... inputs) {
        Map<String, T> map = new HashMap<>();
        for (int i = 0; i < inputs.length; i += 2) {
            String key = (String) inputs[i];
            T value = (T) inputs[i + 1];
            map.put(key, value);
        }
        return map;
    }
}
