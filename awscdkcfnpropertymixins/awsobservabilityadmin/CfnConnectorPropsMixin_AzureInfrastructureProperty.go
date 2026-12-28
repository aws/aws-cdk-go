package awsobservabilityadmin


// The Azure infrastructure that carries the telemetry.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureInfrastructureProperty := &AzureInfrastructureProperty{
//   	EventHubs: &[]interface{}{
//   		&AzureEventHubConfigurationProperty{
//   			PartitionCount: jsii.Number(123),
//   			Tier: jsii.String("tier"),
//   		},
//   	},
//   	FlowLogs: &AzureFlowLogsInfrastructureProperty{
//   		AwsManaged: &AwsManagedProperty{
//   			RetentionDays: jsii.Number(123),
//   		},
//   		CustomerManaged: &CustomerManagedProperty{
//   			StorageAccounts: &[]interface{}{
//   				&AzureFlowLogStorageAccountScopeProperty{
//   					Region: jsii.String("region"),
//   					StorageAccountIds: &[]*string{
//   						jsii.String("storageAccountIds"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	SubscriptionId: jsii.String("subscriptionId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureinfrastructure.html
//
type CfnConnectorPropsMixin_AzureInfrastructureProperty struct {
	// The Event Hubs configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureinfrastructure.html#cfn-observabilityadmin-connector-azureinfrastructure-eventhubs
	//
	EventHubs interface{} `field:"optional" json:"eventHubs" yaml:"eventHubs"`
	// Where Azure flow logs are stored.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureinfrastructure.html#cfn-observabilityadmin-connector-azureinfrastructure-flowlogs
	//
	FlowLogs interface{} `field:"optional" json:"flowLogs" yaml:"flowLogs"`
	// An Azure subscription ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureinfrastructure.html#cfn-observabilityadmin-connector-azureinfrastructure-subscriptionid
	//
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
}

