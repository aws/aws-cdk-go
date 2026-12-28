package awsobservabilityadmin


// An Azure Event Hubs namespace configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureEventHubConfigurationProperty := &AzureEventHubConfigurationProperty{
//   	PartitionCount: jsii.Number(123),
//   	Tier: jsii.String("tier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureeventhubconfiguration.html
//
type CfnConnectorPropsMixin_AzureEventHubConfigurationProperty struct {
	// The number of partitions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureeventhubconfiguration.html#cfn-observabilityadmin-connector-azureeventhubconfiguration-partitioncount
	//
	PartitionCount *float64 `field:"optional" json:"partitionCount" yaml:"partitionCount"`
	// The Event Hubs tier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureeventhubconfiguration.html#cfn-observabilityadmin-connector-azureeventhubconfiguration-tier
	//
	Tier *string `field:"optional" json:"tier" yaml:"tier"`
}

