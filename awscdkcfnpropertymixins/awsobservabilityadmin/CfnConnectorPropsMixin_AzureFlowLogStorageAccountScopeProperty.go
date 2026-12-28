package awsobservabilityadmin


// Flow log storage accounts in one region.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureFlowLogStorageAccountScopeProperty := &AzureFlowLogStorageAccountScopeProperty{
//   	Region: jsii.String("region"),
//   	StorageAccountIds: &[]*string{
//   		jsii.String("storageAccountIds"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogstorageaccountscope.html
//
type CfnConnectorPropsMixin_AzureFlowLogStorageAccountScopeProperty struct {
	// An Azure region name, for example eastus.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogstorageaccountscope.html#cfn-observabilityadmin-connector-azureflowlogstorageaccountscope-region
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
	// The storage account resource IDs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogstorageaccountscope.html#cfn-observabilityadmin-connector-azureflowlogstorageaccountscope-storageaccountids
	//
	StorageAccountIds *[]*string `field:"optional" json:"storageAccountIds" yaml:"storageAccountIds"`
}

