package awsobservabilityadmin


// Flow logs in storage accounts you manage.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   customerManagedProperty := &CustomerManagedProperty{
//   	StorageAccounts: &[]interface{}{
//   		&AzureFlowLogStorageAccountScopeProperty{
//   			Region: jsii.String("region"),
//   			StorageAccountIds: &[]*string{
//   				jsii.String("storageAccountIds"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-customermanaged.html
//
type CfnConnectorPropsMixin_CustomerManagedProperty struct {
	// The storage accounts, grouped by region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-customermanaged.html#cfn-observabilityadmin-connector-customermanaged-storageaccounts
	//
	StorageAccounts interface{} `field:"optional" json:"storageAccounts" yaml:"storageAccounts"`
}

