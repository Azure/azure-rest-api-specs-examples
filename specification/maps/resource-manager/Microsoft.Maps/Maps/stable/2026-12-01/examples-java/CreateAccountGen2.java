
import com.azure.resourcemanager.maps.models.CorsRule;
import com.azure.resourcemanager.maps.models.CorsRules;
import com.azure.resourcemanager.maps.models.Kind;
import com.azure.resourcemanager.maps.models.LocationsItem;
import com.azure.resourcemanager.maps.models.MapsAccountProperties;
import com.azure.resourcemanager.maps.models.Name;
import com.azure.resourcemanager.maps.models.Sku;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Accounts CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/CreateAccountGen2.json
     */
    /**
     * Sample code: Create Gen2 Account.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void createGen2Account(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.accounts().define("myMapsAccount").withRegion("eastus").withExistingResourceGroup("myResourceGroup")
            .withSku(new Sku().withName(Name.G2)).withTags(mapOf("environment", "production"))
            .withProperties(new MapsAccountProperties().withDisableLocalAuth(true)
                .withCors(new CorsRules().withCorsRules(Arrays.asList(new CorsRule()
                    .withAllowedOrigins(Arrays.asList("http://www.contoso.com", "http://www.fabrikam.com")))))
                .withLocations(Arrays.asList(new LocationsItem().withLocationName("northeurope"))))
            .withKind(Kind.GEN2).create();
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
