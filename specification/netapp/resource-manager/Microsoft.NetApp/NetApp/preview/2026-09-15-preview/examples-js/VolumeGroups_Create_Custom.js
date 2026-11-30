const { NetAppManagementClient } = require("@azure/arm-netapp");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a volume group along with specified volumes
 *
 * @summary create a volume group along with specified volumes
 * x-ms-original-file: 2026-09-15-preview/VolumeGroups_Create_Custom.json
 */
async function volumeGroupsCreateCustom() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-0000-0000-0000-000000000000";
  const client = new NetAppManagementClient(credential, subscriptionId);
  const result = await client.volumeGroups.create("myRG", "account1", "group1", {
    location: "westus",
    properties: {
      groupMetaData: {
        applicationIdentifier: "CU2",
        applicationType: "CUSTOM",
        groupDescription: "Volume group",
      },
      volumes: [
        {
          name: "test-cus-data1",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data1",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data1",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data2",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data2",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data2",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data3",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data3",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data3",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data4",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data4",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data4",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data5",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data5",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data5",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data6",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data6",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data6",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data7",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data7",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data7",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data8",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data8",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data8",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data9",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data9",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data9",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data10",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data10",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data10",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data11",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data11",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data11",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
        {
          name: "test-cus-data12",
          properties: {
            capacityPoolResourceId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRG/providers/Microsoft.NetApp/netAppAccounts/account1/capacityPools/pool1",
            creationToken: "test-cus-data12",
            exportPolicy: {
              rules: [
                {
                  allowedClients: "0.0.0.0/0",
                  cifs: false,
                  hasRootAccess: true,
                  kerberos5ReadOnly: false,
                  kerberos5ReadWrite: false,
                  kerberos5IReadOnly: false,
                  kerberos5IReadWrite: false,
                  kerberos5PReadOnly: false,
                  kerberos5PReadWrite: false,
                  nfsv3: false,
                  nfsv41: true,
                  ruleIndex: 1,
                  unixReadOnly: true,
                  unixReadWrite: true,
                },
              ],
            },
            protocolTypes: ["NFSv4.1"],
            serviceLevel: "Premium",
            subnetId:
              "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myRP/providers/Microsoft.Network/virtualNetworks/testvnet3/subnets/testsubnet3",
            throughputMibps: 10,
            usageThreshold: 107374182400,
            volumeSpecName: "data12",
            workloadApplicationType: "AVDFSLogix",
          },
          zones: ["1"],
        },
      ],
    },
  });
  console.log(result);
}
