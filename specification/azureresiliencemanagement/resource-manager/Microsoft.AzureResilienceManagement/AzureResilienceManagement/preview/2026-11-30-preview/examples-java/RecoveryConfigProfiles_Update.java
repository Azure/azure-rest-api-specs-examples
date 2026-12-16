
import com.azure.resourcemanager.resiliencemanagement.fluent.models.RecoveryConfigProfileInner;
import com.azure.resourcemanager.resiliencemanagement.models.RecoveryConfigProfileProperties;
import com.azure.resourcemanager.resiliencemanagement.models.TargetProvisioningMode;
import com.azure.resourcemanager.resiliencemanagement.models.TargetResourceSpec;
import com.azure.resourcemanager.resiliencemanagement.models.VmRecoveryConfig;

/**
 * Samples for RecoveryConfigProfiles Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_Update.json
     */
    /**
     * Sample code: RecoveryConfigProfiles_Update.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryConfigProfilesUpdate(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryConfigProfiles()
            .update("contoso-service-group", "cyber-plan", "azure-vm-default",
                new RecoveryConfigProfileInner().withProperties(new RecoveryConfigProfileProperties()
                    .withWorkloadConfig(new VmRecoveryConfig().withTargetNamePrefix("updated-cr-")
                        .withResourceGroup(new TargetResourceSpec()
                            .withArmResourceType("Microsoft.Resources/resourceGroups")
                            .withProvisioningMode(TargetProvisioningMode.EXISTING).withResourceId(
                                "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg"))
                        .withVirtualNetwork(new TargetResourceSpec()
                            .withArmResourceType("Microsoft.Network/virtualNetworks")
                            .withProvisioningMode(TargetProvisioningMode.EXISTING).withResourceId(
                                "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet"))
                        .withSubnet(new TargetResourceSpec()
                            .withArmResourceType("Microsoft.Network/virtualNetworks/subnets")
                            .withProvisioningMode(TargetProvisioningMode.EXISTING).withResourceId(
                                "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Network/virtualNetworks/cyber-recovery-vnet/subnets/default"))
                        .withStorageAccount(new TargetResourceSpec()
                            .withArmResourceType("Microsoft.Storage/storageAccounts")
                            .withProvisioningMode(TargetProvisioningMode.EXISTING).withResourceId(
                                "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.Storage/storageAccounts/cyberrecoverystorage")))),
                com.azure.core.util.Context.NONE);
    }
}
