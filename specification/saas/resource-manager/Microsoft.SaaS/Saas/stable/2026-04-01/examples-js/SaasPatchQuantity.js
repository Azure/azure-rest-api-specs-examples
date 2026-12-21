const { SaaSClient } = require("@azure/arm-marketplacesaas");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to updates mutable properties or tags on an existing SaaS resource.
 *
 * @summary updates mutable properties or tags on an existing SaaS resource.
 * x-ms-original-file: 2026-04-01/SaasPatchQuantity.json
 */
async function changeQuantity() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "1a950b42-75c2-44a6-ab02-fc0f840997aa";
  const client = new SaaSClient(credential, subscriptionId);
  const result = await client.saasSubscriptionLevel.update("myResourceGroup", "mySaasResource", {
    properties: { quantity: 5 },
  });
  console.log(result);
}
