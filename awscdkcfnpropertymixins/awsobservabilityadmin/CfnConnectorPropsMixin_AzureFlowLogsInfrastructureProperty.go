package awsobservabilityadmin


// Where Azure flow logs are stored.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureFlowLogsInfrastructureProperty := &AzureFlowLogsInfrastructureProperty{
//   	AwsManaged: &AwsManagedProperty{
//   		RetentionDays: jsii.Number(123),
//   	},
//   	CustomerManaged: &CustomerManagedProperty{
//   		StorageAccounts: &[]interface{}{
//   			&AzureFlowLogStorageAccountScopeProperty{
//   				Region: jsii.String("region"),
//   				StorageAccountIds: &[]*string{
//   					jsii.String("storageAccountIds"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogsinfrastructure.html
//
type CfnConnectorPropsMixin_AzureFlowLogsInfrastructureProperty struct {
	// Flow logs in storage that AWS manages.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogsinfrastructure.html#cfn-observabilityadmin-connector-azureflowlogsinfrastructure-awsmanaged
	//
	AwsManaged interface{} `field:"optional" json:"awsManaged" yaml:"awsManaged"`
	// Flow logs in storage accounts you manage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureflowlogsinfrastructure.html#cfn-observabilityadmin-connector-azureflowlogsinfrastructure-customermanaged
	//
	CustomerManaged interface{} `field:"optional" json:"customerManaged" yaml:"customerManaged"`
}

