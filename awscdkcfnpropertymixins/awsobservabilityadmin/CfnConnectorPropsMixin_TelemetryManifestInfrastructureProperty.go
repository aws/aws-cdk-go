package awsobservabilityadmin


// The Azure infrastructure for the telemetry.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   telemetryManifestInfrastructureProperty := &TelemetryManifestInfrastructureProperty{
//   	Azure: &AzureInfrastructureProperty{
//   		EventHubs: &[]interface{}{
//   			&AzureEventHubConfigurationProperty{
//   				PartitionCount: jsii.Number(123),
//   				Tier: jsii.String("tier"),
//   			},
//   		},
//   		FlowLogs: &AzureFlowLogsInfrastructureProperty{
//   			AwsManaged: &AwsManagedProperty{
//   				RetentionDays: jsii.Number(123),
//   			},
//   			CustomerManaged: &CustomerManagedProperty{
//   				StorageAccounts: &[]interface{}{
//   					&AzureFlowLogStorageAccountScopeProperty{
//   						Region: jsii.String("region"),
//   						StorageAccountIds: &[]*string{
//   							jsii.String("storageAccountIds"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		SubscriptionId: jsii.String("subscriptionId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifestinfrastructure.html
//
type CfnConnectorPropsMixin_TelemetryManifestInfrastructureProperty struct {
	// The Azure infrastructure that carries the telemetry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifestinfrastructure.html#cfn-observabilityadmin-connector-telemetrymanifestinfrastructure-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
}

