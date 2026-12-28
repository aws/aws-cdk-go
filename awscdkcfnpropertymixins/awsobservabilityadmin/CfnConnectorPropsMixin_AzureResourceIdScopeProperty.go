package awsobservabilityadmin


// Azure resources in one region.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureResourceIdScopeProperty := &AzureResourceIdScopeProperty{
//   	Region: jsii.String("region"),
//   	ResourceIds: &[]*string{
//   		jsii.String("resourceIds"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureresourceidscope.html
//
type CfnConnectorPropsMixin_AzureResourceIdScopeProperty struct {
	// An Azure region name, for example eastus.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureresourceidscope.html#cfn-observabilityadmin-connector-azureresourceidscope-region
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
	// The Azure resource IDs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureresourceidscope.html#cfn-observabilityadmin-connector-azureresourceidscope-resourceids
	//
	ResourceIds *[]*string `field:"optional" json:"resourceIds" yaml:"resourceIds"`
}

