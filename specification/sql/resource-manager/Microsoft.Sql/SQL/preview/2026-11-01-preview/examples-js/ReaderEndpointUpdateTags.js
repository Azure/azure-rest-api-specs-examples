const { SqlManagementClient } = require("@azure/arm-sql");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to updates a reader endpoint.
 *
 * @summary updates a reader endpoint.
 * x-ms-original-file: 2026-11-01-preview/ReaderEndpointUpdateTags.json
 */
async function updateOnlyTheTagsOfAReaderEndpoint() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-1111-2222-3333-444444444444";
  const client = new SqlManagementClient(credential, subscriptionId);
  const result = await client.readerEndpoints.update(
    "Default",
    "reader-endpoint-server",
    "reader-endpoint-test-1",
    { tags: { tagKey1: "TagValue1Updated", tagKey2: "TagValue2" } },
  );
  console.log(result);
}
