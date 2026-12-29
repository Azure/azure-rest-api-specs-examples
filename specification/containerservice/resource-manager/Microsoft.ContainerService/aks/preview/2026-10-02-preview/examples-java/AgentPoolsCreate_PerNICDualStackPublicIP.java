
import com.azure.resourcemanager.containerservice.fluent.models.AgentPoolInner;
import com.azure.resourcemanager.containerservice.models.AgentPoolNICPublicIPAddressConfiguration;
import com.azure.resourcemanager.containerservice.models.AgentPoolNICPublicIPAddressVersion;
import com.azure.resourcemanager.containerservice.models.AgentPoolNetworkInterface;
import com.azure.resourcemanager.containerservice.models.AgentPoolNetworkInterfaceType;
import com.azure.resourcemanager.containerservice.models.AgentPoolNetworkProfile;
import com.azure.resourcemanager.containerservice.models.AgentPoolType;
import com.azure.resourcemanager.containerservice.models.OSType;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for AgentPools CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-02-preview/AgentPoolsCreate_PerNICDualStackPublicIP.json
     */
    /**
     * Sample code: Create Agent Pool with secondary-NIC IPv4 and IPv6 public IPs in an existing dual-stack cluster.
     * 
     * @param manager Entry point to ContainerServiceManager.
     */
    public static void createAgentPoolWithSecondaryNICIPv4AndIPv6PublicIPsInAnExistingDualStackCluster(
        com.azure.resourcemanager.containerservice.ContainerServiceManager manager) {
        manager.serviceClient().getAgentPools().createOrUpdate("rg1", "dualstackcluster", "agentpool1",
            new AgentPoolInner().withCount(1).withVmSize("Standard_D8s_v3").withOsType(OSType.LINUX)
                .withTypePropertiesType(AgentPoolType.VIRTUAL_MACHINE_SCALE_SETS)
                .withNetworkProfile(new AgentPoolNetworkProfile().withSecondaryNetworkInterfaces(Arrays.asList(
                    new AgentPoolNetworkInterface().withType(AgentPoolNetworkInterfaceType.STANDARD).withVnetSubnetId(
                        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/virtualNetworks/myVNet/subnets/secondary-dual-stack-subnet")
                        .withPublicIPAddressConfigurations(Arrays.asList(new AgentPoolNICPublicIPAddressConfiguration()
                            .withPublicIPAddressVersion(AgentPoolNICPublicIPAddressVersion.IPV4).withPublicIPPrefixID(
                                "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv4"),
                            new AgentPoolNICPublicIPAddressConfiguration()
                                .withPublicIPAddressVersion(AgentPoolNICPublicIPAddressVersion.IPV6)
                                .withPublicIPPrefixID(
                                    "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/publicIPPrefixes/myPrefixIPv6")))))),
            null, null, com.azure.core.util.Context.NONE);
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
