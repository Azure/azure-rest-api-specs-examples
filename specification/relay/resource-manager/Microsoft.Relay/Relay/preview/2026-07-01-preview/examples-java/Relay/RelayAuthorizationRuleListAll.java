
/**
 * Samples for WcfRelays ListAuthorizationRules.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Relay/RelayAuthorizationRuleListAll.json
     */
    /**
     * Sample code: RelayAuthorizationRuleListAll.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void relayAuthorizationRuleListAll(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.wcfRelays().listAuthorizationRules("resourcegroup", "example-RelayNamespace-01", "example-Relay-Wcf-01",
            com.azure.core.util.Context.NONE);
    }
}
