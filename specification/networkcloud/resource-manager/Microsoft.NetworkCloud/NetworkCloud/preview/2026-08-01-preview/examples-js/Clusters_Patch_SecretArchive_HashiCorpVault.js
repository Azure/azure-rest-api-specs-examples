const { NetworkCloud } = require("@azure/arm-networkcloud");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to patch the properties of the provided cluster, or update the tags associated with the cluster. Properties and tag updates can be done independently.
 *
 * @summary patch the properties of the provided cluster, or update the tags associated with the cluster. Properties and tag updates can be done independently.
 * x-ms-original-file: 2026-08-01-preview/Clusters_Patch_SecretArchive_HashiCorpVault.json
 */
async function patchClusterSecretArchiveWithHashiCorpVaultProvider() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "123e4567-e89b-12d3-a456-426655440000";
  const client = new NetworkCloud(credential, subscriptionId);
  const result = await client.clusters.update("resourceGroupName", "clusterName", {
    clusterUpdateParameters: {
      secretArchiveSettings: {
        encryptionPublicKey:
          "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAexamplepublickey\n-----END PUBLIC KEY-----",
        providerConfiguration: {
          applicationRoleId: "edge-credentials-role",
          authenticationMethod: "AppRole",
          authenticationMountPath: "approle",
          keyValueVersion: "V2",
          mountPath: "secret",
          namespace: "edge-credentials",
          pathTemplate: "azure-local/{namespace}/{name}",
          provider: "HashiCorpVault",
        },
        vaultUri: "https://vault.customer.com:8200",
      },
      tags: { key1: "myvalue1", key2: "myvalue2" },
    },
  });
  console.log(result);
}
